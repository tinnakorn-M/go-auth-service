package test

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"go-auth-service/internal/database"
	"go-auth-service/internal/modules/auth"
	"go-auth-service/internal/modules/chat"
	"go-auth-service/internal/modules/expense"
	"go-auth-service/internal/modules/profile"
	"go-auth-service/internal/modules/trip"
	"go-auth-service/internal/repository"
	"go-auth-service/internal/shared/authn"
	sharedcache "go-auth-service/internal/shared/cache"
	sharedmiddleware "go-auth-service/internal/shared/middleware"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestTravelTogetherFlow(t *testing.T) {
	router := newTestRouter(t)

	aliceToken := registerUser(t, router, "alice@example.com", "supersecret1", "Alice")
	bobToken := registerUser(t, router, "bob@example.com", "supersecret1", "Bob")

	profileResponse := performJSONRequest(t, router, http.MethodGet, "/api/v1/me", nil, aliceToken)
	if profileResponse.Code != http.StatusOK {
		t.Fatalf("expected profile status 200, got %d: %s", profileResponse.Code, profileResponse.Body.String())
	}

	tripID := createTrip(t, router, aliceToken)
	joinTrip(t, router, bobToken, tripID)
	addItinerary(t, router, aliceToken, tripID)
	addExpense(t, router, aliceToken, tripID)
	postMessage(t, router, bobToken, tripID)

	balancesResponse := performJSONRequest(t, router, http.MethodGet, "/api/v1/trips/"+tripID+"/balances", nil, aliceToken)
	if balancesResponse.Code != http.StatusOK {
		t.Fatalf("expected balances status 200, got %d: %s", balancesResponse.Code, balancesResponse.Body.String())
	}

	var payload struct {
		Data struct {
			Balances []struct {
				UserID       string `json:"userId"`
				BalanceCents int64  `json:"balanceCents"`
			} `json:"balances"`
			SuggestedSettlements []struct {
				FromUserID  string `json:"fromUserId"`
				ToUserID    string `json:"toUserId"`
				AmountCents int64  `json:"amountCents"`
			} `json:"suggestedSettlements"`
		} `json:"data"`
	}

	decodeJSON(t, balancesResponse.Body.Bytes(), &payload)
	if len(payload.Data.Balances) != 2 {
		t.Fatalf("expected 2 balances, got %d", len(payload.Data.Balances))
	}

	if len(payload.Data.SuggestedSettlements) != 1 {
		t.Fatalf("expected 1 suggested settlement, got %d", len(payload.Data.SuggestedSettlements))
	}

	if payload.Data.SuggestedSettlements[0].AmountCents != 500 {
		t.Fatalf("expected 500-cent settlement, got %+v", payload.Data.SuggestedSettlements[0])
	}

	messagesResponse := performJSONRequest(t, router, http.MethodGet, "/api/v1/trips/"+tripID+"/messages", nil, aliceToken)
	if messagesResponse.Code != http.StatusOK {
		t.Fatalf("expected messages status 200, got %d: %s", messagesResponse.Code, messagesResponse.Body.String())
	}

	var messagesPayload struct {
		Data []map[string]any `json:"data"`
	}
	decodeJSON(t, messagesResponse.Body.Bytes(), &messagesPayload)
	if len(messagesPayload.Data) != 1 {
		t.Fatalf("expected 1 chat message, got %d", len(messagesPayload.Data))
	}
}

func newTestRouter(t *testing.T) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)

	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite database: %v", err)
	}

	if err := database.Migrate(db); err != nil {
		t.Fatalf("migrate test database: %v", err)
	}

	cache := sharedcache.NewNoop()
	tokenManager := authn.NewTokenManager("test", "access-secret", "refresh-secret", time.Hour, 24*time.Hour)
	userRepository := repository.NewGormUserRepository(db)
	refreshTokenRepository := repository.NewGormRefreshTokenRepository(db)
	tripRepository := repository.NewGormTripRepository(db)
	expenseRepository := repository.NewGormExpenseRepository(db)
	chatRepository := repository.NewGormChatRepository(db)

	authHandler := auth.NewHandler(auth.NewService(userRepository, refreshTokenRepository, tokenManager))
	profileHandler := profile.NewHandler(profile.NewService(userRepository, cache, t.TempDir(), "http://localhost"))
	tripHandler := trip.NewHandler(trip.NewService(tripRepository, userRepository, cache))
	expenseHandler := expense.NewHandler(expense.NewService(expenseRepository, tripRepository, userRepository, cache))
	chatHandler := chat.NewHandler(chat.NewService(chatRepository, tripRepository, userRepository))

	router := gin.New()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	router.Use(gin.Recovery())
	router.Use(sharedmiddleware.ErrorHandler(logger))
	router.Use(sharedmiddleware.RequestID())

	v1 := router.Group("/api/v1")
	authHandler.RegisterRoutes(v1.Group("/auth"))

	protected := v1.Group("")
	protected.Use(sharedmiddleware.Auth(tokenManager))
	profileHandler.RegisterRoutes(protected)
	tripHandler.RegisterRoutes(protected)
	expenseHandler.RegisterRoutes(protected)
	chatHandler.RegisterRoutes(protected)

	return router
}

func registerUser(t *testing.T, router *gin.Engine, email string, password string, fullName string) string {
	t.Helper()
	response := performJSONRequest(t, router, http.MethodPost, "/api/v1/auth/register", map[string]any{
		"email":    email,
		"password": password,
		"fullName": fullName,
	}, "")
	if response.Code != http.StatusCreated {
		t.Fatalf("expected register status 201, got %d: %s", response.Code, response.Body.String())
	}

	var payload struct {
		Data struct {
			Tokens struct {
				AccessToken string `json:"accessToken"`
			} `json:"tokens"`
		} `json:"data"`
	}
	decodeJSON(t, response.Body.Bytes(), &payload)
	return payload.Data.Tokens.AccessToken
}

func createTrip(t *testing.T, router *gin.Engine, token string) string {
	t.Helper()
	response := performJSONRequest(t, router, http.MethodPost, "/api/v1/trips", map[string]any{
		"name":        "Tokyo Spring",
		"description": "Cherry blossom itinerary",
		"destination": "Tokyo",
		"visibility":  "public",
		"startDate":   time.Now().UTC().Format(time.RFC3339),
		"endDate":     time.Now().UTC().Add(48 * time.Hour).Format(time.RFC3339),
	}, token)
	if response.Code != http.StatusCreated {
		t.Fatalf("expected create trip status 201, got %d: %s", response.Code, response.Body.String())
	}

	var payload struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	decodeJSON(t, response.Body.Bytes(), &payload)
	return payload.Data.ID
}

func joinTrip(t *testing.T, router *gin.Engine, token string, tripID string) {
	t.Helper()
	response := performJSONRequest(t, router, http.MethodPost, "/api/v1/trips/"+tripID+"/join", map[string]any{}, token)
	if response.Code != http.StatusOK {
		t.Fatalf("expected join trip status 200, got %d: %s", response.Code, response.Body.String())
	}
}

func addItinerary(t *testing.T, router *gin.Engine, token string, tripID string) {
	t.Helper()
	response := performJSONRequest(t, router, http.MethodPost, "/api/v1/trips/"+tripID+"/itinerary", map[string]any{
		"title":       "Visit Senso-ji",
		"description": "Morning temple visit",
		"placeName":   "Senso-ji",
		"address":     "Asakusa, Tokyo",
		"startTime":   time.Now().UTC().Format(time.RFC3339),
		"endTime":     time.Now().UTC().Add(2 * time.Hour).Format(time.RFC3339),
		"sortOrder":   1,
	}, token)
	if response.Code != http.StatusCreated {
		t.Fatalf("expected itinerary status 201, got %d: %s", response.Code, response.Body.String())
	}
}

func addExpense(t *testing.T, router *gin.Engine, token string, tripID string) {
	t.Helper()
	response := performJSONRequest(t, router, http.MethodPost, "/api/v1/trips/"+tripID+"/expenses", map[string]any{
		"title":       "Ramen Dinner",
		"description": "Group dinner",
		"amountCents": 1000,
		"currency":    "JPY",
		"splitMode":   "equal",
		"incurredAt":  time.Now().UTC().Format(time.RFC3339),
	}, token)
	if response.Code != http.StatusCreated {
		t.Fatalf("expected expense status 201, got %d: %s", response.Code, response.Body.String())
	}
}

func postMessage(t *testing.T, router *gin.Engine, token string, tripID string) {
	t.Helper()
	response := performJSONRequest(t, router, http.MethodPost, "/api/v1/trips/"+tripID+"/messages", map[string]any{"content": "Booked the museum tickets."}, token)
	if response.Code != http.StatusCreated {
		t.Fatalf("expected message status 201, got %d: %s", response.Code, response.Body.String())
	}
}

func performJSONRequest(t *testing.T, router *gin.Engine, method string, path string, body any, token string) *httptest.ResponseRecorder {
	t.Helper()

	var requestBody io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal request body: %v", err)
		}
		requestBody = bytes.NewBuffer(encoded)
	}

	request := httptest.NewRequest(method, path, requestBody)
	request.Header.Set("Content-Type", "application/json")
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	return recorder
}

func decodeJSON(t *testing.T, data []byte, target any) {
	t.Helper()
	if err := json.Unmarshal(data, target); err != nil {
		t.Fatalf("decode json response: %v; body=%s", err, string(data))
	}
}
