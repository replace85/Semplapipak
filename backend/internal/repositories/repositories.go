package repositories

import (
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"semplapipak/backend/internal/models"
)

type Page[T any] struct {
	Items []T   `json:"items"`
	Total int64 `json:"total"`
	Page  int   `json:"page"`
	Limit int   `json:"limit"`
}

type Repository struct {
	db *gorm.DB
}

func New(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) DB() *gorm.DB {
	return r.db
}

func (r *Repository) CreateUser(user *models.User) error {
	return r.db.Create(user).Error
}

func (r *Repository) FindUserByEmail(email string) (*models.User, error) {
	var user models.User
	err := r.db.Where("email = ?", strings.ToLower(email)).First(&user).Error
	return &user, err
}

func (r *Repository) FindUserByID(id uuid.UUID) (*models.User, error) {
	var user models.User
	err := r.db.First(&user, "id = ?", id).Error
	return &user, err
}

func (r *Repository) CreateClient(client *models.Client) error {
	return r.db.Create(client).Error
}

func (r *Repository) ListClients(page, limit int, search, sort, order string) (Page[models.Client], error) {
	var total int64
	var clients []models.Client
	query := r.db.Model(&models.Client{})
	if search != "" {
		like := "%" + strings.ToLower(search) + "%"
		query = query.Where("lower(name) LIKE ? OR lower(shop_code) LIKE ?", like, like)
	}
	if err := query.Count(&total).Error; err != nil {
		return Page[models.Client]{}, err
	}
	if sort == "" {
		sort = "created_at"
	}
	if err := query.Order(sort + " " + order).Offset((page - 1) * limit).Limit(limit).Find(&clients).Error; err != nil {
		return Page[models.Client]{}, err
	}
	return Page[models.Client]{Items: clients, Total: total, Page: page, Limit: limit}, nil
}

func (r *Repository) CreateWarehouse(warehouse *models.Warehouse) error {
	return r.db.Create(warehouse).Error
}

func (r *Repository) ListWarehouses() ([]models.Warehouse, error) {
	var warehouses []models.Warehouse
	return warehouses, r.db.Preload("Client").Order("created_at desc").Find(&warehouses).Error
}

func (r *Repository) CreateProduct(product *models.Product) error {
	return r.db.Create(product).Error
}

func (r *Repository) ListProducts(page, limit int, search, sort, order string) (Page[models.Product], error) {
	var total int64
	var products []models.Product
	query := r.db.Model(&models.Product{}).Preload("Client")
	if search != "" {
		like := "%" + strings.ToLower(search) + "%"
		query = query.Where("lower(name) LIKE ? OR lower(sku) LIKE ?", like, like)
	}
	if err := query.Count(&total).Error; err != nil {
		return Page[models.Product]{}, err
	}
	if sort == "" {
		sort = "created_at"
	}
	if err := query.Order(sort + " " + order).Offset((page - 1) * limit).Limit(limit).Find(&products).Error; err != nil {
		return Page[models.Product]{}, err
	}
	return Page[models.Product]{Items: products, Total: total, Page: page, Limit: limit}, nil
}

func (r *Repository) UpsertInventory(inventory *models.Inventory) error {
	var existing models.Inventory
	err := r.db.Where("product_id = ? AND warehouse_id = ?", inventory.ProductID, inventory.WarehouseID).First(&existing).Error
	if err == nil {
		existing.OnHand = inventory.OnHand
		existing.Reserved = inventory.Reserved
		return r.db.Save(&existing).Error
	}
	if err != gorm.ErrRecordNotFound {
		return err
	}
	return r.db.Create(inventory).Error
}

func (r *Repository) ListInventory() ([]models.Inventory, error) {
	var inventory []models.Inventory
	return inventory, r.db.Preload("Product").Preload("Warehouse").Order("updated_at desc").Find(&inventory).Error
}

func (r *Repository) CreateOrder(order *models.Order) error {
	return r.db.Create(order).Error
}

func (r *Repository) ListOrders(page, limit int, sort, orderDir string) (Page[models.Order], error) {
	var total int64
	var orders []models.Order
	query := r.db.Model(&models.Order{}).Preload("Client").Preload("Items")
	if err := query.Count(&total).Error; err != nil {
		return Page[models.Order]{}, err
	}
	if sort == "" {
		sort = "ordered_at"
	}
	if err := query.Order(sort + " " + orderDir).Offset((page - 1) * limit).Limit(limit).Find(&orders).Error; err != nil {
		return Page[models.Order]{}, err
	}
	return Page[models.Order]{Items: orders, Total: total, Page: page, Limit: limit}, nil
}

func (r *Repository) CreateSyncJob(job *models.SyncJob) error {
	return r.db.Create(job).Error
}

func (r *Repository) ListSyncJobs() ([]models.SyncJob, error) {
	var jobs []models.SyncJob
	return jobs, r.db.Order("created_at desc").Limit(25).Find(&jobs).Error
}

func (r *Repository) Dashboard() (map[string]int64, error) {
	result := map[string]int64{}
	for key, model := range map[string]interface{}{
		"clients":    &models.Client{},
		"products":   &models.Product{},
		"orders":     &models.Order{},
		"warehouses": &models.Warehouse{},
	} {
		var count int64
		if err := r.db.Model(model).Count(&count).Error; err != nil {
			return nil, err
		}
		result[key] = count
	}
	return result, nil
}
