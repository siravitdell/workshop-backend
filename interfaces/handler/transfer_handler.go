package handler

import (
	"backend/domain/entity"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

// TransferHandler handles HTTP requests for transfers
type TransferHandler struct {
	transferService entity.TransferService
}

// NewTransferHandler creates a new transfer handler
func NewTransferHandler(transferService entity.TransferService) *TransferHandler {
	return &TransferHandler{
		transferService: transferService,
	}
}

// CreateTransfer handles POST /transfers
func (h *TransferHandler) CreateTransfer(c *fiber.Ctx) error {
	var req entity.TransferCreateRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error":   "VALIDATION_ERROR",
			"message": "Invalid request body",
		})
	}

	// Basic validation
	if req.FromUserID == 0 || req.ToUserID == 0 || req.Amount <= 0 {
		return c.Status(400).JSON(fiber.Map{
			"error":   "VALIDATION_ERROR",
			"message": "fromUserId, toUserId, and amount are required and must be positive",
		})
	}

	if req.Note != nil && len(*req.Note) > 512 {
		return c.Status(400).JSON(fiber.Map{
			"error":   "VALIDATION_ERROR",
			"message": "note cannot exceed 512 characters",
		})
	}

	transfer, err := h.transferService.CreateTransfer(&req)
	if err != nil {
		switch err.Error() {
		case "cannot transfer to yourself":
			return c.Status(422).JSON(fiber.Map{
				"error":   "BUSINESS_RULE_VIOLATION",
				"message": "Cannot transfer points to yourself",
			})
		case "sender user not found", "receiver user not found":
			return c.Status(400).JSON(fiber.Map{
				"error":   "USER_NOT_FOUND",
				"message": err.Error(),
			})
		case "insufficient balance":
			return c.Status(409).JSON(fiber.Map{
				"error":   "INSUFFICIENT_BALANCE",
				"message": "Sender does not have enough points for this transfer",
			})
		default:
			return c.Status(500).JSON(fiber.Map{
				"error":   "INTERNAL_ERROR",
				"message": "Failed to create transfer",
			})
		}
	}

	// Set Idempotency-Key header
	c.Set("Idempotency-Key", transfer.IdempotencyKey)

	return c.Status(201).JSON(fiber.Map{
		"transfer": transfer,
	})
}

// GetTransferByID handles GET /transfers/{id}
func (h *TransferHandler) GetTransferByID(c *fiber.Ctx) error {
	idempotencyKey := c.Params("id")

	if len(idempotencyKey) < 8 || len(idempotencyKey) > 128 {
		return c.Status(400).JSON(fiber.Map{
			"error":   "VALIDATION_ERROR",
			"message": "Invalid transfer ID format",
		})
	}

	transfer, err := h.transferService.GetTransferByIdempotencyKey(idempotencyKey)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return c.Status(404).JSON(fiber.Map{
				"error":   "NOT_FOUND",
				"message": "Transfer not found",
			})
		}
		return c.Status(500).JSON(fiber.Map{
			"error":   "INTERNAL_ERROR",
			"message": "Failed to fetch transfer",
		})
	}

	return c.JSON(fiber.Map{
		"transfer": transfer,
	})
}

// GetTransfersByUserID handles GET /transfers
func (h *TransferHandler) GetTransfersByUserID(c *fiber.Ctx) error {
	// Get required userId query parameter
	userIDStr := c.Query("userId")
	if userIDStr == "" {
		return c.Status(400).JSON(fiber.Map{
			"error":   "VALIDATION_ERROR",
			"message": "userId query parameter is required",
		})
	}

	userID, err := strconv.ParseUint(userIDStr, 10, 32)
	if err != nil || userID < 1 {
		return c.Status(400).JSON(fiber.Map{
			"error":   "VALIDATION_ERROR",
			"message": "userId must be a positive integer",
		})
	}

	// Get optional pagination parameters
	page := 1
	pageSize := 20

	if pageStr := c.Query("page"); pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p >= 1 {
			page = p
		}
	}

	if pageSizeStr := c.Query("pageSize"); pageSizeStr != "" {
		if ps, err := strconv.Atoi(pageSizeStr); err == nil && ps >= 1 && ps <= 200 {
			pageSize = ps
		}
	}

	transfers, total, err := h.transferService.GetTransfersByUserID(uint(userID), page, pageSize)
	if err != nil {
		if err.Error() == "user not found" {
			return c.Status(400).JSON(fiber.Map{
				"error":   "USER_NOT_FOUND",
				"message": "User not found",
			})
		}
		return c.Status(500).JSON(fiber.Map{
			"error":   "INTERNAL_ERROR",
			"message": "Failed to fetch transfers",
		})
	}

	return c.JSON(fiber.Map{
		"data":     transfers,
		"page":     page,
		"pageSize": pageSize,
		"total":    total,
	})
}
