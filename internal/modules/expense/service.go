package expense

import (
	"context"
	"sort"
	"time"

	"go-auth-service/internal/domain"
	"go-auth-service/internal/repository"
	"go-auth-service/internal/shared/apperror"
	"go-auth-service/internal/shared/cache"
)

type SplitInput struct {
	UserID           string
	ShareAmountCents int64
}

type CreateExpenseInput struct {
	Title        string
	Description  string
	AmountCents  int64
	Currency     string
	SplitMode    string
	Participants []SplitInput
	IncurredAt   time.Time
}

type BalancePayload struct {
	Balances             []UserBalancePayload         `json:"balances"`
	SuggestedSettlements []SuggestedSettlementPayload `json:"suggestedSettlements"`
}

type UserBalancePayload struct {
	UserID       string `json:"userId"`
	Email        string `json:"email"`
	FullName     string `json:"fullName"`
	BalanceCents int64  `json:"balanceCents"`
}

type SuggestedSettlementPayload struct {
	FromUserID  string `json:"fromUserId"`
	ToUserID    string `json:"toUserId"`
	AmountCents int64  `json:"amountCents"`
}

type ExpensePayload struct {
	ID           string         `json:"id"`
	TripID       string         `json:"tripId"`
	PaidByUserID string         `json:"paidByUserId"`
	Title        string         `json:"title"`
	Description  string         `json:"description"`
	AmountCents  int64          `json:"amountCents"`
	Currency     string         `json:"currency"`
	SplitMode    string         `json:"splitMode"`
	IncurredAt   time.Time      `json:"incurredAt"`
	Splits       []SplitPayload `json:"splits"`
}

type SplitPayload struct {
	UserID           string `json:"userId"`
	ShareAmountCents int64  `json:"shareAmountCents"`
}

type SettlementPayload struct {
	ID          string     `json:"id"`
	TripID      string     `json:"tripId"`
	FromUserID  string     `json:"fromUserId"`
	ToUserID    string     `json:"toUserId"`
	AmountCents int64      `json:"amountCents"`
	Currency    string     `json:"currency"`
	Status      string     `json:"status"`
	SettledAt   *time.Time `json:"settledAt,omitempty"`
	CreatedAt   time.Time  `json:"createdAt"`
}

type Service struct {
	expenses repository.ExpenseRepository
	trips    repository.TripRepository
	users    repository.UserRepository
	cache    cache.Cache
}

func NewService(expenses repository.ExpenseRepository, trips repository.TripRepository, users repository.UserRepository, cache cache.Cache) *Service {
	return &Service{expenses: expenses, trips: trips, users: users, cache: cache}
}

func (s *Service) CreateExpense(ctx context.Context, userID string, tripID string, input CreateExpenseInput) (*ExpensePayload, error) {
	if err := s.ensureMember(ctx, tripID, userID); err != nil {
		return nil, err
	}

	if input.AmountCents <= 0 {
		return nil, apperror.BadRequest("validation_error", "amountCents must be positive", nil)
	}

	members, err := s.trips.ListMembers(ctx, tripID)
	if err != nil {
		return nil, apperror.Internal("failed to load trip members", err)
	}

	memberSet := map[string]bool{}
	memberIDs := make([]string, 0, len(members))
	for _, member := range members {
		memberSet[member.UserID] = true
		memberIDs = append(memberIDs, member.UserID)
	}

	splits, err := buildSplits(input, memberSet, memberIDs)
	if err != nil {
		return nil, err
	}

	expense := &domain.Expense{
		TripID:       tripID,
		PaidByUserID: userID,
		Title:        input.Title,
		Description:  input.Description,
		AmountCents:  input.AmountCents,
		Currency:     input.Currency,
		SplitMode:    input.SplitMode,
		IncurredAt:   input.IncurredAt,
		CreatedByID:  userID,
	}

	records := make([]domain.ExpenseSplit, 0, len(splits))
	for _, split := range splits {
		records = append(records, domain.ExpenseSplit{UserID: split.UserID, ShareAmountCents: split.ShareAmountCents})
	}

	if err := s.expenses.CreateExpense(ctx, expense, records); err != nil {
		return nil, apperror.Internal("failed to create expense", err)
	}

	_ = s.cache.Delete(ctx, balancesCacheKey(tripID))
	return &ExpensePayload{ID: expense.ID, TripID: expense.TripID, PaidByUserID: expense.PaidByUserID, Title: expense.Title, Description: expense.Description, AmountCents: expense.AmountCents, Currency: expense.Currency, SplitMode: expense.SplitMode, IncurredAt: expense.IncurredAt, Splits: toSplitPayloads(splits)}, nil
}

func (s *Service) ListExpenses(ctx context.Context, userID string, tripID string, limit int, offset int) ([]ExpensePayload, int64, error) {
	if err := s.ensureMember(ctx, tripID, userID); err != nil {
		return nil, 0, err
	}

	expenses, total, err := s.expenses.ListExpenses(ctx, tripID, limit, offset)
	if err != nil {
		return nil, 0, apperror.Internal("failed to list expenses", err)
	}

	allSplits, err := s.expenses.ListExpenseSplitsByTrip(ctx, tripID)
	if err != nil {
		return nil, 0, apperror.Internal("failed to load expense splits", err)
	}

	splitMap := map[string][]SplitPayload{}
	for _, split := range allSplits {
		splitMap[split.ExpenseID] = append(splitMap[split.ExpenseID], SplitPayload{UserID: split.UserID, ShareAmountCents: split.ShareAmountCents})
	}

	payloads := make([]ExpensePayload, 0, len(expenses))
	for _, expense := range expenses {
		payloads = append(payloads, ExpensePayload{ID: expense.ID, TripID: expense.TripID, PaidByUserID: expense.PaidByUserID, Title: expense.Title, Description: expense.Description, AmountCents: expense.AmountCents, Currency: expense.Currency, SplitMode: expense.SplitMode, IncurredAt: expense.IncurredAt, Splits: splitMap[expense.ID]})
	}

	return payloads, total, nil
}

func (s *Service) GetBalances(ctx context.Context, userID string, tripID string) (*BalancePayload, error) {
	if err := s.ensureMember(ctx, tripID, userID); err != nil {
		return nil, err
	}

	cacheKey := balancesCacheKey(tripID)
	var cached BalancePayload
	if found, _ := s.cache.Get(ctx, cacheKey, &cached); found {
		return &cached, nil
	}

	members, err := s.trips.ListMembers(ctx, tripID)
	if err != nil {
		return nil, apperror.Internal("failed to load trip members", err)
	}

	expenses, err := s.expenses.ListExpensesByTrip(ctx, tripID)
	if err != nil {
		return nil, apperror.Internal("failed to load expenses", err)
	}

	splits, err := s.expenses.ListExpenseSplitsByTrip(ctx, tripID)
	if err != nil {
		return nil, apperror.Internal("failed to load splits", err)
	}

	settlements, err := s.expenses.ListSettlements(ctx, tripID)
	if err != nil {
		return nil, apperror.Internal("failed to load settlements", err)
	}

	balances := map[string]int64{}
	for _, member := range members {
		balances[member.UserID] = 0
	}

	for _, expense := range expenses {
		balances[expense.PaidByUserID] += expense.AmountCents
	}

	for _, split := range splits {
		balances[split.UserID] -= split.ShareAmountCents
	}

	for _, settlement := range settlements {
		if settlement.Status != domain.SettlementStatusCompleted {
			continue
		}

		balances[settlement.FromUserID] += settlement.AmountCents
		balances[settlement.ToUserID] -= settlement.AmountCents
	}

	balanceRows := make([]UserBalancePayload, 0, len(members))
	for _, member := range members {
		user, err := s.users.GetByID(ctx, member.UserID)
		if err != nil {
			return nil, apperror.Internal("failed to load user", err)
		}

		balanceRows = append(balanceRows, UserBalancePayload{UserID: user.ID, Email: user.Email, FullName: user.FullName, BalanceCents: balances[user.ID]})
	}

	payload := &BalancePayload{Balances: balanceRows, SuggestedSettlements: suggestSettlements(balances)}
	_ = s.cache.Set(ctx, cacheKey, payload, 2*time.Minute)
	return payload, nil
}

func (s *Service) RecordSettlement(ctx context.Context, tripID string, fromUserID string, toUserID string, amountCents int64, currency string) (*SettlementPayload, error) {
	if err := s.ensureMember(ctx, tripID, fromUserID); err != nil {
		return nil, err
	}

	if err := s.ensureMember(ctx, tripID, toUserID); err != nil {
		return nil, err
	}

	if amountCents <= 0 {
		return nil, apperror.BadRequest("validation_error", "amountCents must be positive", nil)
	}

	now := time.Now().UTC()
	settlement := &domain.Settlement{TripID: tripID, FromUserID: fromUserID, ToUserID: toUserID, AmountCents: amountCents, Currency: currency, Status: domain.SettlementStatusCompleted, SettledAt: &now}
	if err := s.expenses.CreateSettlement(ctx, settlement); err != nil {
		return nil, apperror.Internal("failed to record settlement", err)
	}

	_ = s.cache.Delete(ctx, balancesCacheKey(tripID))
	return &SettlementPayload{ID: settlement.ID, TripID: settlement.TripID, FromUserID: settlement.FromUserID, ToUserID: settlement.ToUserID, AmountCents: settlement.AmountCents, Currency: settlement.Currency, Status: settlement.Status, SettledAt: settlement.SettledAt, CreatedAt: settlement.CreatedAt}, nil
}

func (s *Service) ListSettlements(ctx context.Context, userID string, tripID string) ([]SettlementPayload, error) {
	if err := s.ensureMember(ctx, tripID, userID); err != nil {
		return nil, err
	}

	settlements, err := s.expenses.ListSettlements(ctx, tripID)
	if err != nil {
		return nil, apperror.Internal("failed to list settlements", err)
	}

	payloads := make([]SettlementPayload, 0, len(settlements))
	for _, settlement := range settlements {
		payloads = append(payloads, SettlementPayload{ID: settlement.ID, TripID: settlement.TripID, FromUserID: settlement.FromUserID, ToUserID: settlement.ToUserID, AmountCents: settlement.AmountCents, Currency: settlement.Currency, Status: settlement.Status, SettledAt: settlement.SettledAt, CreatedAt: settlement.CreatedAt})
	}

	return payloads, nil
}

func (s *Service) ensureMember(ctx context.Context, tripID string, userID string) error {
	if _, err := s.trips.GetMember(ctx, tripID, userID); err != nil {
		if repository.IsNotFound(err) {
			return apperror.Forbidden("user is not a member of this trip")
		}

		return apperror.Internal("failed to verify trip membership", err)
	}

	return nil
}

func buildSplits(input CreateExpenseInput, memberSet map[string]bool, defaultMembers []string) ([]SplitInput, error) {
	participants := input.Participants
	if len(participants) == 0 {
		participants = make([]SplitInput, 0, len(defaultMembers))
		for _, memberID := range defaultMembers {
			participants = append(participants, SplitInput{UserID: memberID})
		}
	}

	for _, participant := range participants {
		if !memberSet[participant.UserID] {
			return nil, apperror.BadRequest("validation_error", "all participants must be trip members", nil)
		}
	}

	if input.SplitMode == domain.SplitModeEqual {
		share := input.AmountCents / int64(len(participants))
		remainder := input.AmountCents % int64(len(participants))
		for index := range participants {
			participants[index].ShareAmountCents = share
			if remainder > 0 {
				participants[index].ShareAmountCents++
				remainder--
			}
		}

		return participants, nil
	}

	if input.SplitMode != domain.SplitModeCustom {
		return nil, apperror.BadRequest("validation_error", "splitMode must be equal or custom", nil)
	}

	var total int64
	for _, participant := range participants {
		total += participant.ShareAmountCents
	}

	if total != input.AmountCents {
		return nil, apperror.BadRequest("validation_error", "custom split total must equal amountCents", nil)
	}

	return participants, nil
}

func suggestSettlements(balances map[string]int64) []SuggestedSettlementPayload {
	type balanceNode struct {
		userID string
		amount int64
	}

	creditors := make([]balanceNode, 0)
	debtors := make([]balanceNode, 0)
	for userID, amount := range balances {
		if amount > 0 {
			creditors = append(creditors, balanceNode{userID: userID, amount: amount})
		}
		if amount < 0 {
			debtors = append(debtors, balanceNode{userID: userID, amount: -amount})
		}
	}

	sort.Slice(creditors, func(i int, j int) bool { return creditors[i].amount > creditors[j].amount })
	sort.Slice(debtors, func(i int, j int) bool { return debtors[i].amount > debtors[j].amount })

	settlements := make([]SuggestedSettlementPayload, 0)
	creditorIndex := 0
	debtorIndex := 0
	for creditorIndex < len(creditors) && debtorIndex < len(debtors) {
		amount := creditors[creditorIndex].amount
		if debtors[debtorIndex].amount < amount {
			amount = debtors[debtorIndex].amount
		}

		settlements = append(settlements, SuggestedSettlementPayload{FromUserID: debtors[debtorIndex].userID, ToUserID: creditors[creditorIndex].userID, AmountCents: amount})
		creditors[creditorIndex].amount -= amount
		debtors[debtorIndex].amount -= amount

		if creditors[creditorIndex].amount == 0 {
			creditorIndex++
		}
		if debtors[debtorIndex].amount == 0 {
			debtorIndex++
		}
	}

	return settlements
}

func toSplitPayloads(items []SplitInput) []SplitPayload {
	payloads := make([]SplitPayload, 0, len(items))
	for _, item := range items {
		payloads = append(payloads, SplitPayload{UserID: item.UserID, ShareAmountCents: item.ShareAmountCents})
	}

	return payloads
}

func balancesCacheKey(tripID string) string {
	return "balances:" + tripID
}
