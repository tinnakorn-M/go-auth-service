package repository

import (
	"context"

	"go-auth-service/internal/domain"

	"gorm.io/gorm"
)

type ExpenseRepository interface {
	CreateExpense(ctx context.Context, expense *domain.Expense, splits []domain.ExpenseSplit) error
	ListExpenses(ctx context.Context, tripID string, limit int, offset int) ([]domain.Expense, int64, error)
	ListExpensesByTrip(ctx context.Context, tripID string) ([]domain.Expense, error)
	ListExpenseSplitsByTrip(ctx context.Context, tripID string) ([]domain.ExpenseSplit, error)
	CreateSettlement(ctx context.Context, settlement *domain.Settlement) error
	ListSettlements(ctx context.Context, tripID string) ([]domain.Settlement, error)
}

type GormExpenseRepository struct {
	db *gorm.DB
}

func NewGormExpenseRepository(db *gorm.DB) *GormExpenseRepository {
	return &GormExpenseRepository{db: db}
}

func (r *GormExpenseRepository) CreateExpense(ctx context.Context, expense *domain.Expense, splits []domain.ExpenseSplit) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(expense).Error; err != nil {
			return err
		}

		for index := range splits {
			splits[index].ExpenseID = expense.ID
		}

		return tx.Create(&splits).Error
	})
}

func (r *GormExpenseRepository) ListExpenses(ctx context.Context, tripID string, limit int, offset int) ([]domain.Expense, int64, error) {
	query := r.db.WithContext(ctx).Model(&domain.Expense{}).Where("trip_id = ?", tripID)

	var count int64
	if err := query.Count(&count).Error; err != nil {
		return nil, 0, err
	}

	var expenses []domain.Expense
	err := query.Order("incurred_at DESC").Limit(limit).Offset(offset).Find(&expenses).Error
	return expenses, count, err
}

func (r *GormExpenseRepository) ListExpensesByTrip(ctx context.Context, tripID string) ([]domain.Expense, error) {
	var expenses []domain.Expense
	err := r.db.WithContext(ctx).Where("trip_id = ?", tripID).Order("incurred_at ASC").Find(&expenses).Error
	return expenses, err
}

func (r *GormExpenseRepository) ListExpenseSplitsByTrip(ctx context.Context, tripID string) ([]domain.ExpenseSplit, error) {
	var splits []domain.ExpenseSplit
	err := r.db.WithContext(ctx).
		Table("expense_splits").
		Select("expense_splits.*").
		Joins("JOIN expenses ON expenses.id = expense_splits.expense_id").
		Where("expenses.trip_id = ?", tripID).
		Find(&splits).Error
	return splits, err
}

func (r *GormExpenseRepository) CreateSettlement(ctx context.Context, settlement *domain.Settlement) error {
	return r.db.WithContext(ctx).Create(settlement).Error
}

func (r *GormExpenseRepository) ListSettlements(ctx context.Context, tripID string) ([]domain.Settlement, error) {
	var settlements []domain.Settlement
	err := r.db.WithContext(ctx).Where("trip_id = ?", tripID).Order("created_at DESC").Find(&settlements).Error
	return settlements, err
}
