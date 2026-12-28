package dashboard

import (
	"context"
	"errors"
	"fmt"
	"time"

	models "expense-tracker/models/entities"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// Constant
const (
	incomeType      = "income"
	expenseType     = "expense"
	bangkokTimezone = "Asia/Bangkok"
)

var (
	ErrInvalidDateRange    = errors.New("invalid date range")
	ErrInvalidGroupBy      = errors.New("group_by must be day or month")
	ErrInvalidCashflowDate = errors.New("invalid cashflow date range")
	ErrInvalidUserID       = errors.New("invalid user id")
)

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{
		db: db,
	}
}

func (s *Service) GetSummary(ctx context.Context, userID uuid.UUID, from, to *time.Time) (*SummaryResponse, error) {
	if err := validateDateRange(from, to); err != nil {
		return nil, err
	}

	income, err := s.sumTransactions(
		ctx,
		userID,
		incomeType,
		from,
		to,
	)
	if err != nil {
		return nil, fmt.Errorf("get total income: %w", err)
	}

	expense, err := s.sumTransactions(
		ctx,
		userID,
		expenseType,
		from,
		to,
	)
	if err != nil {
		return nil, fmt.Errorf("get total expense: %w", err)
	}

	return &SummaryResponse{
		TotalIncome:  income,
		TotalExpense: expense,
		Balance:      income.Sub(expense),
	}, nil
}

func (s *Service) sumTransactions(ctx context.Context, userID uuid.UUID, txType string, from, to *time.Time) (decimal.Decimal, error) {
	var total decimal.Decimal

	query := s.db.WithContext(ctx).
		Model(&models.Transaction{}).
		Select("COALESCE(SUM(amount), 0)").
		Where("user_id = ?", userID).
		Where("type = ?", txType)

	if from != nil {
		query = query.Where("transaction_date >= ?", *from)
	}

	if to != nil {
		query = query.Where("transaction_date < ?", *to)
	}

	if err := query.Scan(&total).Error; err != nil {
		return decimal.Zero, err
	}

	return total, nil
}

func validateDateRange(from, to *time.Time) error {
	if (from == nil) != (to == nil) {
		return ErrInvalidDateRange
	}

	if from != nil && !from.Before(*to) {
		return ErrInvalidDateRange
	}

	return nil
}

func (s *Service) GetCashflow(ctx context.Context, userID string, from, to time.Time) ([]CashflowResponse, error) {
	ownerID, err := uuid.Parse(userID)
	if err != nil {
		return nil, ErrInvalidUserID
	}

	location, err := time.LoadLocation(bangkokTimezone)
	if err != nil {
		return nil, fmt.Errorf("load timezone: %w", err)
	}

	startDate := from.In(location)
	endDate := to.In(location)

	startDate = time.Date(startDate.Year(), startDate.Month(), startDate.Day(), 0, 0, 0, 0, location)
	endDate = time.Date(endDate.Year(), endDate.Month(), endDate.Day(), 0, 0, 0, 0, location)

	if endDate.Before(startDate) {
		return nil, ErrInvalidCashflowDate
	}

	endExclusive := endDate.AddDate(0, 0, 1)

	firstMonth := time.Date(startDate.Year(), startDate.Month(), 1, 0, 0, 0, 0, location)
	lastMonth := time.Date(endDate.Year(), endDate.Month(), 1, 0, 0, 0, 0, location)

	monthlyTotal := s.db.
		Table("transactions").
		Select(`
			DATE_TRUNC('month', transaction_date AT TIME ZONE 'Asia/Bangkok')::date AS month,

			SUM(amount) FILTER (WHERE type = 'income') AS income,
			
			SUM(amount) FILTER(WHERE type = 'expense') AS expense
		`).
		Where("user_id = ?", ownerID).
		Where("transaction_date >= ?", startDate).
		Where("transaction_date < ?", endExclusive).
		Group(`DATE_TRUNC('month', transaction_date AT TIME ZONE 'Asia/Bangkok')::date`)

	months := s.db.
		Table(`
			generate_series(
				?::date,
				?::date,
				INTERVAL '1 month'
			) AS generated_month
			`,
			firstMonth.Format("2006-01-02"),
			lastMonth.Format("2006-01-02"),
		).
		Select(`generated_month::date AS month`)

	var result []CashflowResponse

	err = s.db.WithContext(ctx).
		Table("(?) AS months", months).
		Select(`
			TO_CHAR(months.month, 'YYYY-MM') AS period,
			COALESCE(monthly_totals.income, 0) AS income,
			COALESCE(monthly_totals.expense, 0) AS expense
		`).
		Joins(`
			LEFT JOIN (?) AS monthly_totals
			ON months.month = monthly_totals.month
		`, monthlyTotal).
		Order("months.month ASC").
		Scan(&result).Error

	if err != nil {
		return nil, fmt.Errorf("get monthly cashflow: %w", err)
	}

	return result, nil
}
