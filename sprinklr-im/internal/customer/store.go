package customer

import (
	"encoding/json"
	"math"

	"github.com/sprinklr/im-core/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Store struct {
	db *gorm.DB
}

func NewStore(db *gorm.DB) *Store {
	return &Store{db: db}
}

// Migrate auto-creates/updates the sprinklr_customers table.
func (s *Store) Migrate() error {
	return s.db.AutoMigrate(&Customer{})
}

type ListParams struct {
	Env      string
	Search   string
	Page     int
	PageSize int
}

type ListResult struct {
	Customers  []Customer `json:"customers"`
	Total      int64      `json:"total"`
	Page       int        `json:"page"`
	PageSize   int        `json:"page_size"`
	TotalPages int        `json:"total_pages"`
}

func (s *Store) List(params ListParams) (ListResult, error) {
	if params.Page < 1 {
		params.Page = 1
	}
	if params.PageSize < 1 || params.PageSize > 200 {
		params.PageSize = 50
	}

	q := s.db.Model(&Customer{})
	if params.Env != "" {
		q = q.Where("env = ?", params.Env)
	}
	if params.Search != "" {
		term := "%" + params.Search + "%"
		q = q.Where("partner ILIKE ? OR partner_id ILIKE ? OR dns ILIKE ?", term, term, term)
	}

	var total int64
	if err := q.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return ListResult{}, err
	}

	totalPages := int(math.Ceil(float64(total) / float64(params.PageSize)))
	if totalPages == 0 {
		totalPages = 1
	}
	if params.Page > totalPages {
		params.Page = totalPages
	}

	var customers []Customer
	err := q.Order("partner asc").
		Offset((params.Page - 1) * params.PageSize).
		Limit(params.PageSize).
		Find(&customers).Error

	return ListResult{
		Customers:  customers,
		Total:      total,
		Page:       params.Page,
		PageSize:   params.PageSize,
		TotalPages: totalPages,
	}, err
}

func (s *Store) GetByPartnerID(partnerID string) (*Customer, error) {
	var c Customer
	err := s.db.Where("partner_id = ?", partnerID).First(&c).Error
	return &c, err
}

// IncidentsByCustomerID returns incidents linked to the given customer, newest
// first. An incident is linked either via the dedicated customer_id column or by
// referencing the customer's display name in metadata.extended_details.customers
// (the array written when a customer is selected in the extended-details form).
func (s *Store) IncidentsByCustomerID(partnerID string, severity, state string) ([]models.Incident, error) {
	var incidents []models.Incident

	q := s.db.
		Preload("Tickets").
		Preload("Bridges").
		Order("created_at desc")

	// Resolve the customer's display name so we can also match incidents that
	// reference it only by name in extended_details.customers (a JSON array of
	// name strings). Build the @> operand with json.Marshal rather than
	// fmt.Sprintf("[%q]", ...): %q is Go-quoting, not JSON encoding, so names
	// containing backslashes or certain runes could produce a non-lossless or
	// invalid JSON literal. If marshalling fails, fall back to ID-only matching.
	if cust, err := s.GetByPartnerID(partnerID); err == nil && cust.Partner != "" {
		if operand, mErr := json.Marshal([]string{cust.Partner}); mErr == nil {
			q = q.Where(
				"customer_id = ? OR (metadata->'extended_details'->'customers') @> ?::jsonb",
				partnerID, string(operand),
			)
		} else {
			q = q.Where("customer_id = ?", partnerID)
		}
	} else {
		q = q.Where("customer_id = ?", partnerID)
	}
	if severity != "" {
		q = q.Where("severity = ?", severity)
	}
	if state != "" {
		rawStates := splitStates(state)
		q = q.Where("current_state IN ?", rawStates)
	}
	return incidents, q.Find(&incidents).Error
}

func splitStates(s string) []string {
	out := []string{}
	start := 0
	for i := 0; i <= len(s); i++ {
		if i == len(s) || s[i] == ',' {
			if part := s[start:i]; part != "" {
				out = append(out, part)
			}
			start = i + 1
		}
	}
	return out
}

// BulkUpsert inserts or updates customers in batches of 500 to stay under
// PostgreSQL's 65535 bind-parameter limit. Uses ON CONFLICT DO UPDATE so
// re-running the seed is always safe.
func (s *Store) BulkUpsert(customers []Customer) error {
	if len(customers) == 0 {
		return nil
	}
	return s.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "id"}},
		DoUpdates: clause.AssignmentColumns([]string{"dns", "elb", "lb_name", "env", "partner", "partner_id", "type", "space_hostname", "login_hostname", "neo_hostname", "cdn_name", "cdn_origin", "netsuite_id"}),
	}).CreateInBatches(&customers, 500).Error
}

