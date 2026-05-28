package validators

import "time"

type RegisterRequest struct {
	Email    string `json:"email" binding:"required,email,max=255"`
	Name     string `json:"name" binding:"required,min=2,max=120"`
	Password string `json:"password" binding:"required,min=12,max=128"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email,max=255"`
	Password string `json:"password" binding:"required,min=1,max=128"`
}

type ClientRequest struct {
	Name     string `json:"name" binding:"required,min=2,max=160"`
	ShopCode string `json:"shopCode" binding:"required,min=2,max=80"`
	Status   string `json:"status" binding:"required,oneof=active paused"`
}

type WarehouseRequest struct {
	ClientID string `json:"clientId" binding:"required,uuid"`
	Name     string `json:"name" binding:"required,min=2,max=160"`
	Code     string `json:"code" binding:"required,min=2,max=80"`
}

type ProductRequest struct {
	ClientID   string `json:"clientId" binding:"required,uuid"`
	SKU        string `json:"sku" binding:"required,min=2,max=100"`
	Name       string `json:"name" binding:"required,min=2,max=220"`
	Status     string `json:"status" binding:"required,oneof=active paused archived"`
	PriceCents int64  `json:"priceCents" binding:"min=0"`
}

type InventoryRequest struct {
	ClientID    string `json:"clientId" binding:"required,uuid"`
	ProductID   string `json:"productId" binding:"required,uuid"`
	WarehouseID string `json:"warehouseId" binding:"required,uuid"`
	OnHand      int    `json:"onHand" binding:"min=0"`
	Reserved    int    `json:"reserved" binding:"min=0"`
}

type SyncOrderRequest struct {
	ClientID   string             `json:"clientId" binding:"required,uuid"`
	ExternalID string             `json:"externalId" binding:"required,min=2,max=120"`
	Status     string             `json:"status" binding:"required,oneof=pending paid shipped cancelled"`
	TotalCents int64              `json:"totalCents" binding:"min=0"`
	OrderedAt  time.Time          `json:"orderedAt" binding:"required"`
	Items      []OrderItemRequest `json:"items" binding:"required,min=1,dive"`
}

type OrderItemRequest struct {
	ProductID string `json:"productId" binding:"required,uuid"`
	SKU       string `json:"sku" binding:"required,min=2,max=100"`
	Quantity  int    `json:"quantity" binding:"required,min=1"`
	UnitCents int64  `json:"unitCents" binding:"min=0"`
}

type SyncJobRequest struct {
	ClientID string `json:"clientId" binding:"required,uuid"`
	Type     string `json:"type" binding:"required,oneof=orders products inventory warehouses forecast"`
}

type ListQuery struct {
	Page   int    `form:"page,default=1" binding:"min=1"`
	Limit  int    `form:"limit,default=20" binding:"min=1,max=100"`
	Search string `form:"search" binding:"max=120"`
	Sort   string `form:"sort" binding:"omitempty,oneof=created_at updated_at name sku ordered_at"`
	Order  string `form:"order,default=desc" binding:"oneof=asc desc"`
}
