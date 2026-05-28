package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Role string

const (
	RoleAdmin   Role = "admin"
	RoleManager Role = "manager"
)

type User struct {
	ID           uuid.UUID `json:"id" gorm:"type:uuid;primaryKey"`
	Email        string    `json:"email" gorm:"size:255;not null;uniqueIndex"`
	Name         string    `json:"name" gorm:"size:120;not null"`
	PasswordHash string    `json:"-" gorm:"size:255;not null"`
	Role         Role      `json:"role" gorm:"size:32;not null;default:manager"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

type Client struct {
	ID        uuid.UUID `json:"id" gorm:"type:uuid;primaryKey"`
	Name      string    `json:"name" gorm:"size:160;not null;uniqueIndex"`
	ShopCode  string    `json:"shopCode" gorm:"size:80;not null;uniqueIndex"`
	Status    string    `json:"status" gorm:"size:32;not null;index"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type Warehouse struct {
	ID        uuid.UUID `json:"id" gorm:"type:uuid;primaryKey"`
	ClientID  uuid.UUID `json:"clientId" gorm:"type:uuid;not null;index"`
	Client    Client    `json:"client"`
	Name      string    `json:"name" gorm:"size:160;not null"`
	Code      string    `json:"code" gorm:"size:80;not null;uniqueIndex:idx_client_warehouse_code"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type Product struct {
	ID         uuid.UUID `json:"id" gorm:"type:uuid;primaryKey"`
	ClientID   uuid.UUID `json:"clientId" gorm:"type:uuid;not null;index"`
	Client     Client    `json:"client"`
	SKU        string    `json:"sku" gorm:"size:100;not null;uniqueIndex:idx_client_sku"`
	Name       string    `json:"name" gorm:"size:220;not null"`
	Status     string    `json:"status" gorm:"size:32;not null;index"`
	PriceCents int64     `json:"priceCents" gorm:"not null;default:0"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
}

type Inventory struct {
	ID          uuid.UUID `json:"id" gorm:"type:uuid;primaryKey"`
	ClientID    uuid.UUID `json:"clientId" gorm:"type:uuid;not null;index"`
	ProductID   uuid.UUID `json:"productId" gorm:"type:uuid;not null;uniqueIndex:idx_product_warehouse"`
	WarehouseID uuid.UUID `json:"warehouseId" gorm:"type:uuid;not null;uniqueIndex:idx_product_warehouse"`
	Product     Product   `json:"product"`
	Warehouse   Warehouse `json:"warehouse"`
	OnHand      int       `json:"onHand" gorm:"not null;default:0"`
	Reserved    int       `json:"reserved" gorm:"not null;default:0"`
	UpdatedAt   time.Time `json:"updatedAt"`
	CreatedAt   time.Time `json:"createdAt"`
}

type Order struct {
	ID         uuid.UUID   `json:"id" gorm:"type:uuid;primaryKey"`
	ClientID   uuid.UUID   `json:"clientId" gorm:"type:uuid;not null;index"`
	Client     Client      `json:"client"`
	ExternalID string      `json:"externalId" gorm:"size:120;not null;uniqueIndex:idx_client_external_order"`
	Status     string      `json:"status" gorm:"size:32;not null;index"`
	TotalCents int64       `json:"totalCents" gorm:"not null;default:0"`
	OrderedAt  time.Time   `json:"orderedAt" gorm:"not null;index"`
	Items      []OrderItem `json:"items"`
	CreatedAt  time.Time   `json:"createdAt"`
	UpdatedAt  time.Time   `json:"updatedAt"`
}

type OrderItem struct {
	ID        uuid.UUID `json:"id" gorm:"type:uuid;primaryKey"`
	OrderID   uuid.UUID `json:"orderId" gorm:"type:uuid;not null;index"`
	ProductID uuid.UUID `json:"productId" gorm:"type:uuid;not null;index"`
	SKU       string    `json:"sku" gorm:"size:100;not null"`
	Quantity  int       `json:"quantity" gorm:"not null"`
	UnitCents int64     `json:"unitCents" gorm:"not null;default:0"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type Forecast struct {
	ID             uuid.UUID `json:"id" gorm:"type:uuid;primaryKey"`
	ClientID       uuid.UUID `json:"clientId" gorm:"type:uuid;not null;index"`
	ProductID      uuid.UUID `json:"productId" gorm:"type:uuid;not null;index"`
	Product        Product   `json:"product"`
	PeriodStart    time.Time `json:"periodStart" gorm:"not null;index"`
	PeriodEnd      time.Time `json:"periodEnd" gorm:"not null;index"`
	ExpectedDemand int       `json:"expectedDemand" gorm:"not null"`
	RecommendedBuy int       `json:"recommendedBuy" gorm:"not null"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
}

type SyncJob struct {
	ID         uuid.UUID  `json:"id" gorm:"type:uuid;primaryKey"`
	ClientID   uuid.UUID  `json:"clientId" gorm:"type:uuid;not null;index"`
	Type       string     `json:"type" gorm:"size:40;not null;index"`
	Status     string     `json:"status" gorm:"size:32;not null;index"`
	Message    string     `json:"message" gorm:"size:500"`
	StartedAt  *time.Time `json:"startedAt"`
	FinishedAt *time.Time `json:"finishedAt"`
	CreatedAt  time.Time  `json:"createdAt"`
	UpdatedAt  time.Time  `json:"updatedAt"`
}

func (u *User) BeforeCreate(tx *gorm.DB) error       { u.ID = uuid.New(); return nil }
func (c *Client) BeforeCreate(tx *gorm.DB) error     { c.ID = uuid.New(); return nil }
func (w *Warehouse) BeforeCreate(tx *gorm.DB) error  { w.ID = uuid.New(); return nil }
func (p *Product) BeforeCreate(tx *gorm.DB) error    { p.ID = uuid.New(); return nil }
func (i *Inventory) BeforeCreate(tx *gorm.DB) error  { i.ID = uuid.New(); return nil }
func (o *Order) BeforeCreate(tx *gorm.DB) error      { o.ID = uuid.New(); return nil }
func (oi *OrderItem) BeforeCreate(tx *gorm.DB) error { oi.ID = uuid.New(); return nil }
func (f *Forecast) BeforeCreate(tx *gorm.DB) error   { f.ID = uuid.New(); return nil }
func (s *SyncJob) BeforeCreate(tx *gorm.DB) error    { s.ID = uuid.New(); return nil }
