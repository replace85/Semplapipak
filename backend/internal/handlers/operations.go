package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"semplapipak/backend/internal/repositories"
	"semplapipak/backend/internal/services"
	"semplapipak/backend/internal/validators"
)

type OperationsHandler struct {
	repo *repositories.Repository
	ops  *services.OperationsService
}

func NewOperationsHandler(repo *repositories.Repository, ops *services.OperationsService) *OperationsHandler {
	return &OperationsHandler{repo: repo, ops: ops}
}

func (h *OperationsHandler) Dashboard(c *gin.Context) {
	data, err := h.repo.Dashboard()
	if err != nil {
		Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", nil)
		return
	}
	Respond(c, http.StatusOK, data, "Success")
}

func (h *OperationsHandler) CreateClient(c *gin.Context) {
	var req validators.ClientRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	client, err := h.ops.CreateClient(req)
	if err != nil {
		Fail(c, http.StatusBadRequest, "CREATE_CLIENT_FAILED", "Unable to create client")
		return
	}
	Respond(c, http.StatusCreated, client, "Success")
}

func (h *OperationsHandler) ListClients(c *gin.Context) {
	var query validators.ListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	page, err := h.repo.ListClients(query.Page, query.Limit, query.Search, query.Sort, query.Order)
	if err != nil {
		Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", nil)
		return
	}
	Respond(c, http.StatusOK, page, "Success")
}

func (h *OperationsHandler) CreateWarehouse(c *gin.Context) {
	var req validators.WarehouseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	warehouse, err := h.ops.CreateWarehouse(req)
	if err != nil {
		Fail(c, http.StatusBadRequest, "CREATE_WAREHOUSE_FAILED", "Unable to create warehouse")
		return
	}
	Respond(c, http.StatusCreated, warehouse, "Success")
}

func (h *OperationsHandler) ListWarehouses(c *gin.Context) {
	warehouses, err := h.repo.ListWarehouses()
	if err != nil {
		Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", nil)
		return
	}
	Respond(c, http.StatusOK, warehouses, "Success")
}

func (h *OperationsHandler) CreateProduct(c *gin.Context) {
	var req validators.ProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	product, err := h.ops.CreateProduct(req)
	if err != nil {
		Fail(c, http.StatusBadRequest, "CREATE_PRODUCT_FAILED", "Unable to create product")
		return
	}
	Respond(c, http.StatusCreated, product, "Success")
}

func (h *OperationsHandler) ListProducts(c *gin.Context) {
	var query validators.ListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	page, err := h.repo.ListProducts(query.Page, query.Limit, query.Search, query.Sort, query.Order)
	if err != nil {
		Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", nil)
		return
	}
	Respond(c, http.StatusOK, page, "Success")
}

func (h *OperationsHandler) UpsertInventory(c *gin.Context) {
	var req validators.InventoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	inventory, err := h.ops.UpsertInventory(req)
	if err != nil {
		Fail(c, http.StatusBadRequest, "UPSERT_INVENTORY_FAILED", "Unable to update inventory")
		return
	}
	Respond(c, http.StatusOK, inventory, "Success")
}

func (h *OperationsHandler) ListInventory(c *gin.Context) {
	inventory, err := h.repo.ListInventory()
	if err != nil {
		Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", nil)
		return
	}
	Respond(c, http.StatusOK, inventory, "Success")
}

func (h *OperationsHandler) SyncOrder(c *gin.Context) {
	var req validators.SyncOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	order, err := h.ops.SyncOrder(req)
	if err != nil {
		Fail(c, http.StatusBadRequest, "SYNC_ORDER_FAILED", "Unable to sync order")
		return
	}
	Respond(c, http.StatusCreated, order, "Success")
}

func (h *OperationsHandler) ListOrders(c *gin.Context) {
	var query validators.ListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	page, err := h.repo.ListOrders(query.Page, query.Limit, query.Sort, query.Order)
	if err != nil {
		Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", nil)
		return
	}
	Respond(c, http.StatusOK, page, "Success")
}

func (h *OperationsHandler) CreateSyncJob(c *gin.Context) {
	var req validators.SyncJobRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	job, err := h.ops.CreateSyncJob(req)
	if err != nil {
		Fail(c, http.StatusBadRequest, "CREATE_SYNC_JOB_FAILED", "Unable to create sync job")
		return
	}
	Respond(c, http.StatusAccepted, job, "Success")
}

func (h *OperationsHandler) ListSyncJobs(c *gin.Context) {
	jobs, err := h.repo.ListSyncJobs()
	if err != nil {
		Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", nil)
		return
	}
	Respond(c, http.StatusOK, jobs, "Success")
}
