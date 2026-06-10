package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"subscriptions-service/internal/dto"
	"subscriptions-service/internal/model"
	"subscriptions-service/internal/repository"
	"subscriptions-service/internal/service"
	"subscriptions-service/internal/utils"
)

type SubscriptionHandler struct {
	service *service.SubscriptionService
	log     *slog.Logger
}

func NewSubscriptionHandler(service *service.SubscriptionService, log *slog.Logger) *SubscriptionHandler {
	return &SubscriptionHandler{
		service: service,
		log:     log,
	}
}

// Create godoc
// @Summary Создать подписку
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param request body dto.CreateSubscriptionRequest true "Данные подписки"
// @Success 201 {object} dto.SubscriptionResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /api/v1/subscriptions [post]
func (h *SubscriptionHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateSubscriptionRequest
	if err := decodeJSON(r, &req); err != nil {
		h.log.Warn("invalid create request body", slog.String("error", err.Error()))
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	sub, err := subscriptionFromCreateRequest(req)
	if err != nil {
		h.log.Warn("create subscription validation failed", slog.String("error", err.Error()))
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.service.Create(r.Context(), sub); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create subscription")
		return
	}

	writeJSON(w, http.StatusCreated, subscriptionToResponse(*sub))
}

// Get godoc
// @Summary Получить подписку по ID
// @Tags subscriptions
// @Produce json
// @Param id path string true "UUID подписки"
// @Success 200 {object} dto.SubscriptionResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 404 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /api/v1/subscriptions/{id} [get]
func (h *SubscriptionHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, ok := h.parseID(w, r)
	if !ok {
		return
	}

	sub, err := h.service.GetByID(r.Context(), id)
	if errors.Is(err, service.ErrNotFound) {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to get subscription")
		return
	}

	writeJSON(w, http.StatusOK, subscriptionToResponse(*sub))
}

// Update godoc
// @Summary Обновить подписку
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param id path string true "UUID подписки"
// @Param request body dto.UpdateSubscriptionRequest true "Новые данные подписки"
// @Success 200 {object} dto.SubscriptionResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 404 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /api/v1/subscriptions/{id} [put]
func (h *SubscriptionHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := h.parseID(w, r)
	if !ok {
		return
	}

	var req dto.UpdateSubscriptionRequest
	if err := decodeJSON(r, &req); err != nil {
		h.log.Warn("invalid update request body", slog.String("error", err.Error()))
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	sub, err := subscriptionFromUpdateRequest(id, req)
	if err != nil {
		h.log.Warn("update subscription validation failed", slog.String("error", err.Error()))
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.service.Update(r.Context(), sub); err != nil {
		if errors.Is(err, service.ErrNotFound) {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}

		writeError(w, http.StatusInternalServerError, "failed to update subscription")
		return
	}

	writeJSON(w, http.StatusOK, subscriptionToResponse(*sub))
}

// Delete godoc
// @Summary Удалить подписку
// @Tags subscriptions
// @Param id path string true "UUID подписки"
// @Success 204
// @Failure 400 {object} dto.ErrorResponse
// @Failure 404 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /api/v1/subscriptions/{id} [delete]
func (h *SubscriptionHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, ok := h.parseID(w, r)
	if !ok {
		return
	}

	if err := h.service.Delete(r.Context(), id); err != nil {
		if errors.Is(err, service.ErrNotFound) {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}

		writeError(w, http.StatusInternalServerError, "failed to delete subscription")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// List godoc
// @Summary Получить список подписок
// @Tags subscriptions
// @Produce json
// @Param user_id query string false "UUID пользователя"
// @Param service_name query string false "Название сервиса"
// @Param limit query int false "Количество записей"
// @Param offset query int false "Смещение"
// @Success 200 {object} dto.ListSubscriptionsResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /api/v1/subscriptions [get]
func (h *SubscriptionHandler) List(w http.ResponseWriter, r *http.Request) {
	filter, err := parseListFilter(r)
	if err != nil {
		h.log.Warn("list subscription validation failed", slog.String("error", err.Error()))
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	items, err := h.service.List(r.Context(), filter)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list subscriptions")
		return
	}

	response := dto.ListSubscriptionsResponse{
		Items:  make([]dto.SubscriptionResponse, 0, len(items)),
		Limit:  filter.Limit,
		Offset: filter.Offset,
	}
	for _, item := range items {
		response.Items = append(response.Items, subscriptionToResponse(item))
	}

	writeJSON(w, http.StatusOK, response)
}

// Total godoc
// @Summary Посчитать суммарную стоимость подписок за период
// @Tags subscriptions
// @Produce json
// @Param from query string true "Начало периода в формате MM-YYYY"
// @Param to query string true "Конец периода в формате MM-YYYY"
// @Param user_id query string false "UUID пользователя"
// @Param service_name query string false "Название сервиса"
// @Success 200 {object} dto.TotalResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /api/v1/subscriptions/total [get]
func (h *SubscriptionHandler) Total(w http.ResponseWriter, r *http.Request) {
	filter, err := parseTotalFilter(r)
	if err != nil {
		h.log.Warn("total validation failed", slog.String("error", err.Error()))
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	total, err := h.service.Total(r.Context(), filter)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to calculate total")
		return
	}

	writeJSON(w, http.StatusOK, dto.TotalResponse{Total: total})
}

func (h *SubscriptionHandler) parseID(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		h.log.Warn("invalid subscription id", slog.String("error", err.Error()))
		writeError(w, http.StatusBadRequest, "invalid subscription id")
		return uuid.Nil, false
	}

	return id, true
}

func decodeJSON(r *http.Request, dst any) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	return decoder.Decode(dst)
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, dto.ErrorResponse{Error: message})
}

func subscriptionFromCreateRequest(req dto.CreateSubscriptionRequest) (*model.Subscription, error) {
	return buildSubscription(uuid.Nil, req.ServiceName, req.Price, req.UserID, req.StartDate, req.EndDate)
}

func subscriptionFromUpdateRequest(id uuid.UUID, req dto.UpdateSubscriptionRequest) (*model.Subscription, error) {
	return buildSubscription(id, req.ServiceName, req.Price, req.UserID, req.StartDate, req.EndDate)
}

func buildSubscription(id uuid.UUID, serviceName string, price int, userIDValue string, startDateValue string, endDateValue *string) (*model.Subscription, error) {
	serviceName = strings.TrimSpace(serviceName)
	if serviceName == "" {
		return nil, errors.New("service_name is required")
	}
	if len(serviceName) > 255 {
		return nil, errors.New("service_name is too long")
	}
	if price <= 0 {
		return nil, errors.New("price must be greater than 0")
	}

	userID, err := uuid.Parse(userIDValue)
	if err != nil {
		return nil, errors.New("invalid user_id format")
	}

	startDate, err := utils.ParseMonth(startDateValue, "start_date")
	if err != nil {
		return nil, err
	}

	parsedEndDate, err := parseOptionalMonth(endDateValue, "end_date")
	if err != nil {
		return nil, err
	}
	if parsedEndDate != nil && parsedEndDate.Before(startDate) {
		return nil, errors.New("end_date cannot be earlier than start_date")
	}

	sub := &model.Subscription{
		ID:          id,
		ServiceName: serviceName,
		Price:       price,
		UserID:      userID,
		StartDate:   startDate,
	}

	if parsedEndDate != nil {
		sub.EndDate = parsedEndDate
	}

	return sub, nil
}

func parseOptionalMonth(value *string, fieldName string) (*time.Time, error) {
	if value == nil || strings.TrimSpace(*value) == "" {
		return nil, nil
	}

	parsed, err := utils.ParseMonth(*value, fieldName)
	if err != nil {
		return nil, err
	}

	return &parsed, nil
}

func parseListFilter(r *http.Request) (repository.ListFilter, error) {
	query := r.URL.Query()

	filter := repository.ListFilter{
		ServiceName: strings.TrimSpace(query.Get("service_name")),
		Limit:       20,
		Offset:      0,
	}

	if value := strings.TrimSpace(query.Get("user_id")); value != "" {
		userID, err := uuid.Parse(value)
		if err != nil {
			return filter, errors.New("invalid user_id format")
		}
		filter.UserID = &userID
	}

	limit, err := parsePositiveInt(query.Get("limit"), 20, "limit")
	if err != nil {
		return filter, err
	}
	offset, err := parseNonNegativeInt(query.Get("offset"), 0, "offset")
	if err != nil {
		return filter, err
	}

	filter.Limit = limit
	filter.Offset = offset

	return filter, nil
}

func parseTotalFilter(r *http.Request) (repository.TotalFilter, error) {
	query := r.URL.Query()

	from, err := utils.ParseMonth(query.Get("from"), "from")
	if err != nil {
		return repository.TotalFilter{}, err
	}

	to, err := utils.ParseMonth(query.Get("to"), "to")
	if err != nil {
		return repository.TotalFilter{}, err
	}

	if to.Before(from) {
		return repository.TotalFilter{}, errors.New("to cannot be earlier than from")
	}

	filter := repository.TotalFilter{
		From:        from,
		To:          to,
		ServiceName: strings.TrimSpace(query.Get("service_name")),
	}

	if value := strings.TrimSpace(query.Get("user_id")); value != "" {
		userID, err := uuid.Parse(value)
		if err != nil {
			return filter, errors.New("invalid user_id format")
		}
		filter.UserID = &userID
	}

	return filter, nil
}

func parsePositiveInt(value string, fallback int, fieldName string) (int, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return fallback, nil
	}

	result, err := strconv.Atoi(value)
	if err != nil || result <= 0 {
		return 0, errors.New(fieldName + " must be a positive integer")
	}

	if result > 100 {
		return 100, nil
	}

	return result, nil
}

func parseNonNegativeInt(value string, fallback int, fieldName string) (int, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return fallback, nil
	}

	result, err := strconv.Atoi(value)
	if err != nil || result < 0 {
		return 0, errors.New(fieldName + " must be a non-negative integer")
	}

	return result, nil
}

func subscriptionToResponse(sub model.Subscription) dto.SubscriptionResponse {
	var endDate *string
	if sub.EndDate != nil {
		value := utils.FormatMonth(*sub.EndDate)
		endDate = &value
	}

	return dto.SubscriptionResponse{
		ID:          sub.ID.String(),
		ServiceName: sub.ServiceName,
		Price:       sub.Price,
		UserID:      sub.UserID.String(),
		StartDate:   utils.FormatMonth(sub.StartDate),
		EndDate:     endDate,
		CreatedAt:   sub.CreatedAt,
		UpdatedAt:   sub.UpdatedAt,
	}
}
