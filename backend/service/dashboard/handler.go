package dashboard

import (
	"context"
	"errors"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

// Constant
const (
	requestTimeout          = 5 * time.Second
	msgInternalServerError  = "internal server error"
	invalidDateRangeMessage = "invalid date range"
	dateLayout              = "2006-01-02"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

func getUserID(c fiber.Ctx) (uuid.UUID, bool) {
	value, ok := c.Locals("userID").(string)
	if !ok || value == "" {
		return uuid.Nil, false
	}

	userID, err := uuid.Parse(value)
	if err != nil {
		return uuid.Nil, false
	}

	return userID, true
}

func (h *Handler) GetSummary(c fiber.Ctx) error {
	userID, ok := getUserID(c)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}

	from, to, err := parseDateRange(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": invalidDateRangeMessage,
		})
	}

	ctx, cancel := context.WithTimeout(c.Context(), requestTimeout)
	defer cancel()

	result, err := h.service.GetSummary(ctx, userID, from, to)
	if err != nil {
		if errors.Is(err, ErrInvalidDateRange) {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": invalidDateRangeMessage,
			})
		}

		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": msgInternalServerError,
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "get dashboard summary success",
		"data":    result,
	})
}

func parseDateRange(c fiber.Ctx) (*time.Time, *time.Time, error) {
	fromValue := c.Query("from")
	toValue := c.Query("to")

	if fromValue == "" && toValue == "" {
		return nil, nil, nil
	}

	if fromValue == "" || toValue == "" {
		return nil, nil, ErrInvalidDateRange
	}

	location, err := time.LoadLocation("Asia/Bangkok")
	if err != nil {
		return nil, nil, err
	}

	from, err := time.ParseInLocation(dateLayout, fromValue, location)
	if err != nil {
		return nil, nil, ErrInvalidDateRange
	}

	to, err := time.ParseInLocation(dateLayout, toValue, location)
	if err != nil {
		return nil, nil, ErrInvalidDateRange
	}

	if to.Before(from) {
		return nil, nil, ErrInvalidDateRange
	}

	// Include the entire end date
	endDate := to.AddDate(0, 0, 1)

	return &from, &endDate, nil
}

func (h *Handler) GetCashflow(c fiber.Ctx) error {
	userID, ok := c.Locals("userID").(string)
	if !ok || userID == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"message": "unauthorized",
		})
	}

	fromParam := c.Query("from")
	toParam := c.Query("to")

	// fmt.Printf("URL: %s\n", c.OriginalURL())
	// fmt.Printf("Query: %+v\n", c.Queries())
	// fmt.Printf("From: %q\n", fromParam)
	// fmt.Printf("To: %q\n", toParam)

	if fromParam == "" || toParam == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "from and to are required",
		})
	}

	from, err := time.Parse(dateLayout, fromParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "invalid from date format (expected YYYY-MM-DD)",
		})
	}

	to, err := time.Parse(dateLayout, toParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "invalid to date format (expected YYYY-MM-DD)",
		})
	}

	if to.Before(from) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "to date must not be before from date",
		})
	}

	ctx, cancel := context.WithTimeout(c.Context(), 5*time.Second)
	defer cancel()

	result, err := h.service.GetCashflow(ctx, userID, from, to)
	if err != nil {
		if errors.Is(err, ErrInvalidUserID) {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"message": "invalid user id",
			})
		}

		if errors.Is(err, ErrInvalidCashflowDate) {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"message": invalidDateRangeMessage,
			})
		}

		// fmt.Printf("GetCashflow: %v\n", err)

		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "failed to get dashboard cashflow",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"data":    result,
		"message": "get dashboard cashflow success",
	})
}
