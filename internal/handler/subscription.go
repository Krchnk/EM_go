package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	appMiddleware "github.com/Krchnk/EM_go/internal/middleware"
	"github.com/Krchnk/EM_go/internal/model"
	"github.com/Krchnk/EM_go/internal/repository"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// SubscriptionHandler handles HTTP requests for subscriptions.
type SubscriptionHandler struct {
	repo *repository.SubscriptionRepository
	log  *slog.Logger
}

// New creates a new SubscriptionHandler.
func New(repo *repository.SubscriptionRepository, log *slog.Logger) *SubscriptionHandler {
	return &SubscriptionHandler{repo: repo, log: log}
}

// log returns the request-scoped logger (carries request_id, method, path).
// Falls back to the handler-level logger if middleware was not applied.
func (h *SubscriptionHandler) reqLog(r *http.Request) *slog.Logger {
	return appMiddleware.FromContext(r.Context())
}

// Create godoc
// @Summary      Create a subscription
// @Description  Creates a new subscription record for a user
// @Tags         subscriptions
// @Accept       json
// @Produce      json
// @Param        subscription  body      model.CreateRequest       true  "Subscription data"
// @Success      201           {object}  model.SubscriptionResponse
// @Failure      400           {object}  ErrorResponse
// @Failure      500           {object}  ErrorResponse
// @Router       /subscriptions [post]
func (h *SubscriptionHandler) Create(w http.ResponseWriter, r *http.Request) {
	log := h.reqLog(r)
	log.Info("create subscription: request received")

	var req model.CreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Warn("create subscription: cannot decode body", slog.String("err", err.Error()))
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	log.Debug("create subscription: body parsed",
		slog.String("service_name", req.ServiceName),
		slog.String("user_id", req.UserID),
		slog.String("start_date", req.StartDate),
		slog.Int("price", req.Price),
	)

	sub, err := requestToSubscription(req.ServiceName, req.Price, req.UserID, req.StartDate, req.EndDate)
	if err != nil {
		log.Warn("create subscription: validation failed",
			slog.String("service_name", req.ServiceName),
			slog.String("user_id", req.UserID),
			slog.String("err", err.Error()),
		)
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	log.Debug("create subscription: storing in database",
		slog.String("service_name", sub.ServiceName),
		slog.String("user_id", sub.UserID.String()),
	)

	created, err := h.repo.Create(r.Context(), sub)
	if err != nil {
		log.Error("create subscription: database error",
			slog.String("service_name", req.ServiceName),
			slog.String("user_id", req.UserID),
			slog.String("err", err.Error()),
		)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	log.Info("create subscription: success",
		slog.String("id", created.ID.String()),
		slog.String("service_name", created.ServiceName),
		slog.String("user_id", created.UserID.String()),
		slog.Int("price", created.Price),
		slog.String("start_date", created.StartDate.Format(model.DateLayout)),
	)
	writeJSON(w, http.StatusCreated, created.ToResponse())
}

// GetByID godoc
// @Summary      Get a subscription by ID
// @Description  Returns a single subscription by its UUID
// @Tags         subscriptions
// @Produce      json
// @Param        id   path      string  true  "Subscription ID (UUID)"
// @Success      200  {object}  model.SubscriptionResponse
// @Failure      400  {object}  ErrorResponse
// @Failure      404  {object}  ErrorResponse
// @Failure      500  {object}  ErrorResponse
// @Router       /subscriptions/{id} [get]
func (h *SubscriptionHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	rawID := chi.URLParam(r, "id")
	log := h.reqLog(r)
	log.Info("get subscription: request received", slog.String("id", rawID))

	id, err := parseUUID(rawID)
	if err != nil {
		log.Warn("get subscription: invalid uuid",
			slog.String("raw_id", rawID),
			slog.String("err", err.Error()),
		)
		writeError(w, http.StatusBadRequest, "invalid subscription id")
		return
	}

	log.Debug("get subscription: querying database", slog.String("id", id.String()))

	sub, err := h.repo.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			log.Warn("get subscription: not found", slog.String("id", id.String()))
			writeError(w, http.StatusNotFound, "subscription not found")
			return
		}
		log.Error("get subscription: database error",
			slog.String("id", id.String()),
			slog.String("err", err.Error()),
		)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	log.Info("get subscription: success",
		slog.String("id", sub.ID.String()),
		slog.String("service_name", sub.ServiceName),
		slog.String("user_id", sub.UserID.String()),
	)
	writeJSON(w, http.StatusOK, sub.ToResponse())
}

// Update godoc
// @Summary      Update a subscription
// @Description  Fully replaces a subscription record
// @Tags         subscriptions
// @Accept       json
// @Produce      json
// @Param        id            path      string              true  "Subscription ID (UUID)"
// @Param        subscription  body      model.UpdateRequest true  "Updated subscription data"
// @Success      200           {object}  model.SubscriptionResponse
// @Failure      400           {object}  ErrorResponse
// @Failure      404           {object}  ErrorResponse
// @Failure      500           {object}  ErrorResponse
// @Router       /subscriptions/{id} [put]
func (h *SubscriptionHandler) Update(w http.ResponseWriter, r *http.Request) {
	rawID := chi.URLParam(r, "id")
	log := h.reqLog(r)
	log.Info("update subscription: request received", slog.String("id", rawID))

	id, err := parseUUID(rawID)
	if err != nil {
		log.Warn("update subscription: invalid uuid",
			slog.String("raw_id", rawID),
			slog.String("err", err.Error()),
		)
		writeError(w, http.StatusBadRequest, "invalid subscription id")
		return
	}

	var req model.UpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Warn("update subscription: cannot decode body",
			slog.String("id", id.String()),
			slog.String("err", err.Error()),
		)
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	log.Debug("update subscription: body parsed",
		slog.String("id", id.String()),
		slog.String("service_name", req.ServiceName),
		slog.String("user_id", req.UserID),
		slog.Int("price", req.Price),
	)

	sub, err := requestToSubscription(req.ServiceName, req.Price, req.UserID, req.StartDate, req.EndDate)
	if err != nil {
		log.Warn("update subscription: validation failed",
			slog.String("id", id.String()),
			slog.String("service_name", req.ServiceName),
			slog.String("err", err.Error()),
		)
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	log.Debug("update subscription: sending to database", slog.String("id", id.String()))

	updated, err := h.repo.Update(r.Context(), id, sub)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			log.Warn("update subscription: not found", slog.String("id", id.String()))
			writeError(w, http.StatusNotFound, "subscription not found")
			return
		}
		log.Error("update subscription: database error",
			slog.String("id", id.String()),
			slog.String("err", err.Error()),
		)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	log.Info("update subscription: success",
		slog.String("id", updated.ID.String()),
		slog.String("service_name", updated.ServiceName),
		slog.String("user_id", updated.UserID.String()),
		slog.Int("price", updated.Price),
	)
	writeJSON(w, http.StatusOK, updated.ToResponse())
}

// Delete godoc
// @Summary      Delete a subscription
// @Description  Deletes a subscription by its UUID
// @Tags         subscriptions
// @Param        id  path  string  true  "Subscription ID (UUID)"
// @Success      204
// @Failure      400  {object}  ErrorResponse
// @Failure      404  {object}  ErrorResponse
// @Failure      500  {object}  ErrorResponse
// @Router       /subscriptions/{id} [delete]
func (h *SubscriptionHandler) Delete(w http.ResponseWriter, r *http.Request) {
	rawID := chi.URLParam(r, "id")
	log := h.reqLog(r)
	log.Info("delete subscription: request received", slog.String("id", rawID))

	id, err := parseUUID(rawID)
	if err != nil {
		log.Warn("delete subscription: invalid uuid",
			slog.String("raw_id", rawID),
			slog.String("err", err.Error()),
		)
		writeError(w, http.StatusBadRequest, "invalid subscription id")
		return
	}

	log.Debug("delete subscription: executing in database", slog.String("id", id.String()))

	if err := h.repo.Delete(r.Context(), id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			log.Warn("delete subscription: not found", slog.String("id", id.String()))
			writeError(w, http.StatusNotFound, "subscription not found")
			return
		}
		log.Error("delete subscription: database error",
			slog.String("id", id.String()),
			slog.String("err", err.Error()),
		)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	log.Info("delete subscription: success", slog.String("id", id.String()))
	w.WriteHeader(http.StatusNoContent)
}

// List godoc
// @Summary      List subscriptions
// @Description  Returns all subscriptions with optional filtering by user_id and service_name
// @Tags         subscriptions
// @Produce      json
// @Param        user_id       query     string  false  "Filter by user UUID"
// @Param        service_name  query     string  false  "Filter by service name (partial match)"
// @Success      200  {array}   model.SubscriptionResponse
// @Failure      400  {object}  ErrorResponse
// @Failure      500  {object}  ErrorResponse
// @Router       /subscriptions [get]
func (h *SubscriptionHandler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	log := h.reqLog(r)
	log.Info("list subscriptions: request received",
		slog.String("user_id_filter", q.Get("user_id")),
		slog.String("service_name_filter", q.Get("service_name")),
	)

	var f model.ListFilter

	if rawUserID := q.Get("user_id"); rawUserID != "" {
		uid, err := parseUUID(rawUserID)
		if err != nil {
			log.Warn("list subscriptions: invalid user_id filter",
				slog.String("raw_user_id", rawUserID),
				slog.String("err", err.Error()),
			)
			writeError(w, http.StatusBadRequest, "invalid user_id")
			return
		}
		f.UserID = &uid
		log.Debug("list subscriptions: user_id filter applied", slog.String("user_id", uid.String()))
	}

	if sn := q.Get("service_name"); sn != "" {
		f.ServiceName = &sn
		log.Debug("list subscriptions: service_name filter applied", slog.String("service_name", sn))
	}

	log.Debug("list subscriptions: querying database")

	subs, err := h.repo.List(r.Context(), f)
	if err != nil {
		log.Error("list subscriptions: database error", slog.String("err", err.Error()))
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	log.Info("list subscriptions: success", slog.Int("count", len(subs)))

	resp := make([]model.SubscriptionResponse, 0, len(subs))
	for _, s := range subs {
		resp = append(resp, s.ToResponse())
	}
	writeJSON(w, http.StatusOK, resp)
}

// TotalCost godoc
// @Summary      Calculate total subscription cost
// @Description  Returns the sum of subscription prices for a selected period with optional filters
// @Tags         subscriptions
// @Produce      json
// @Param        from          query     string  true   "Period start month (MM-YYYY)"
// @Param        to            query     string  true   "Period end month (MM-YYYY)"
// @Param        user_id       query     string  false  "Filter by user UUID"
// @Param        service_name  query     string  false  "Filter by service name (partial match)"
// @Success      200  {object}  model.CostResponse
// @Failure      400  {object}  ErrorResponse
// @Failure      500  {object}  ErrorResponse
// @Router       /subscriptions/cost [get]
func (h *SubscriptionHandler) TotalCost(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	log := h.reqLog(r)
	log.Info("total cost: request received",
		slog.String("from", q.Get("from")),
		slog.String("to", q.Get("to")),
		slog.String("user_id_filter", q.Get("user_id")),
		slog.String("service_name_filter", q.Get("service_name")),
	)

	fromStr := q.Get("from")
	toStr := q.Get("to")
	if fromStr == "" || toStr == "" {
		log.Warn("total cost: missing required query params",
			slog.String("from", fromStr),
			slog.String("to", toStr),
		)
		writeError(w, http.StatusBadRequest, "'from' and 'to' query params are required (MM-YYYY)")
		return
	}

	from, err := parseMonthDate(fromStr)
	if err != nil {
		log.Warn("total cost: invalid 'from' date",
			slog.String("from", fromStr),
			slog.String("err", err.Error()),
		)
		writeError(w, http.StatusBadRequest, "invalid 'from' date, use MM-YYYY")
		return
	}

	to, err := parseMonthDate(toStr)
	if err != nil {
		log.Warn("total cost: invalid 'to' date",
			slog.String("to", toStr),
			slog.String("err", err.Error()),
		)
		writeError(w, http.StatusBadRequest, "invalid 'to' date, use MM-YYYY")
		return
	}

	if from.After(to) {
		log.Warn("total cost: 'from' is after 'to'",
			slog.String("from", fromStr),
			slog.String("to", toStr),
		)
		writeError(w, http.StatusBadRequest, "'from' must be before or equal to 'to'")
		return
	}

	var f model.CostFilter
	f.From = from
	f.To = to

	if rawUserID := q.Get("user_id"); rawUserID != "" {
		uid, err := parseUUID(rawUserID)
		if err != nil {
			log.Warn("total cost: invalid user_id filter",
				slog.String("raw_user_id", rawUserID),
				slog.String("err", err.Error()),
			)
			writeError(w, http.StatusBadRequest, "invalid user_id")
			return
		}
		f.UserID = &uid
		log.Debug("total cost: user_id filter applied", slog.String("user_id", uid.String()))
	}

	if sn := q.Get("service_name"); sn != "" {
		f.ServiceName = &sn
		log.Debug("total cost: service_name filter applied", slog.String("service_name", sn))
	}

	log.Debug("total cost: querying database",
		slog.String("from", from.Format(model.DateLayout)),
		slog.String("to", to.Format(model.DateLayout)),
	)

	total, err := h.repo.TotalCost(r.Context(), f)
	if err != nil {
		log.Error("total cost: database error",
			slog.String("from", fromStr),
			slog.String("to", toStr),
			slog.String("err", err.Error()),
		)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	log.Info("total cost: success",
		slog.String("from", fromStr),
		slog.String("to", toStr),
		slog.Int("total_cost", total),
	)
	writeJSON(w, http.StatusOK, model.CostResponse{TotalCost: total})
}

// --- utilities ---

// ErrorResponse is the standard error envelope.
type ErrorResponse struct {
	Error string `json:"error" example:"subscription not found"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, ErrorResponse{Error: msg})
}

func parseUUID(s string) (uuid.UUID, error) {
	return uuid.Parse(s)
}

func parseMonthDate(s string) (time.Time, error) {
	return time.Parse("01-2006", s)
}

func requestToSubscription(
	serviceName string,
	price int,
	userIDStr string,
	startDateStr string,
	endDateStr *string,
) (*model.Subscription, error) {
	if serviceName == "" {
		return nil, fmt.Errorf("service_name is required")
	}
	if price < 0 {
		return nil, fmt.Errorf("price must be >= 0")
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return nil, fmt.Errorf("invalid user_id: %w", err)
	}

	startDate, err := time.Parse("01-2006", startDateStr)
	if err != nil {
		return nil, fmt.Errorf("invalid start_date, use MM-YYYY: %w", err)
	}

	var endDate *time.Time
	if endDateStr != nil && *endDateStr != "" {
		ed, err := time.Parse("01-2006", *endDateStr)
		if err != nil {
			return nil, fmt.Errorf("invalid end_date, use MM-YYYY: %w", err)
		}
		if ed.Before(startDate) {
			return nil, fmt.Errorf("end_date must be >= start_date")
		}
		endDate = &ed
	}

	return &model.Subscription{
		ServiceName: serviceName,
		Price:       price,
		UserID:      userID,
		StartDate:   startDate,
		EndDate:     endDate,
	}, nil
}
