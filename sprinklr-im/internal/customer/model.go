package customer

// Customer mirrors the partner/customer record from the Sprinklr platform.
// This model lives in sprinklr-im (not im-core) because it is Sprinklr-specific
// and would not be part of the open-source core.
type Customer struct {
	ID        string  `gorm:"primaryKey"         json:"id"`
	DNS       string  `gorm:"not null"            json:"dns"`
	ELB       string  `                           json:"elb"`
	LBName    *string `                           json:"lbName"`
	Env       string  `gorm:"not null;index"      json:"env"`
	Partner   string  `gorm:"not null"            json:"partner"`
	PartnerID string  `gorm:"not null;index"      json:"partnerId"`
	Type      string  `gorm:"not null"            json:"type"`

	SpaceHostname  *string `json:"spaceHostname"`
	LoginHostname  *string `json:"loginHostname"`
	NeoHostname    *string `json:"neoHostname"`
	CdnName        *string `json:"cdnName"`
	CdnOrigin      *string `json:"cdnOrigin"`
	NetsuiteID     *string `json:"netsuiteId"`
}

func (Customer) TableName() string { return "sprinklr_customers" }
