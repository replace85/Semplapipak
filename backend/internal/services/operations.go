package services

import (
	"time"

	"github.com/google/uuid"

	"semplapipak/backend/internal/models"
	"semplapipak/backend/internal/repositories"
	"semplapipak/backend/internal/validators"
)

type OperationsService struct {
	repo *repositories.Repository
}

func NewOperationsService(repo *repositories.Repository) *OperationsService {
	return &OperationsService{repo: repo}
}

func (s *OperationsService) CreateClient(req validators.ClientRequest) (*models.Client, error) {
	client := &models.Client{Name: req.Name, ShopCode: req.ShopCode, Status: req.Status}
	return client, s.repo.CreateClient(client)
}

func (s *OperationsService) CreateWarehouse(req validators.WarehouseRequest) (*models.Warehouse, error) {
	clientID, _ := uuid.Parse(req.ClientID)
	warehouse := &models.Warehouse{ClientID: clientID, Name: req.Name, Code: req.Code}
	return warehouse, s.repo.CreateWarehouse(warehouse)
}

func (s *OperationsService) CreateProduct(req validators.ProductRequest) (*models.Product, error) {
	clientID, _ := uuid.Parse(req.ClientID)
	product := &models.Product{ClientID: clientID, SKU: req.SKU, Name: req.Name, Status: req.Status, PriceCents: req.PriceCents}
	return product, s.repo.CreateProduct(product)
}

func (s *OperationsService) UpsertInventory(req validators.InventoryRequest) (*models.Inventory, error) {
	clientID, _ := uuid.Parse(req.ClientID)
	productID, _ := uuid.Parse(req.ProductID)
	warehouseID, _ := uuid.Parse(req.WarehouseID)
	inventory := &models.Inventory{ClientID: clientID, ProductID: productID, WarehouseID: warehouseID, OnHand: req.OnHand, Reserved: req.Reserved}
	return inventory, s.repo.UpsertInventory(inventory)
}

func (s *OperationsService) SyncOrder(req validators.SyncOrderRequest) (*models.Order, error) {
	clientID, _ := uuid.Parse(req.ClientID)
	items := make([]models.OrderItem, 0, len(req.Items))
	for _, item := range req.Items {
		productID, _ := uuid.Parse(item.ProductID)
		items = append(items, models.OrderItem{ProductID: productID, SKU: item.SKU, Quantity: item.Quantity, UnitCents: item.UnitCents})
	}
	order := &models.Order{ClientID: clientID, ExternalID: req.ExternalID, Status: req.Status, TotalCents: req.TotalCents, OrderedAt: req.OrderedAt, Items: items}
	return order, s.repo.CreateOrder(order)
}

func (s *OperationsService) CreateSyncJob(req validators.SyncJobRequest) (*models.SyncJob, error) {
	clientID, _ := uuid.Parse(req.ClientID)
	now := time.Now()
	job := &models.SyncJob{ClientID: clientID, Type: req.Type, Status: "queued", Message: "Sync queued for worker processing", StartedAt: &now}
	return job, s.repo.CreateSyncJob(job)
}
