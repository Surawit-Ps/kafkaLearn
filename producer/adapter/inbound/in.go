package inbound

import (
	"log"
	"producer/core/entity"
	"producer/core/ports"
	"github.com/gofiber/fiber/v2"
)

type BankAccountHandler struct {
	Service ports.BankAccountService
}

func NewBankAccountHandler(service ports.BankAccountService) *BankAccountHandler {
	return &BankAccountHandler{Service: service}
}

func (h *BankAccountHandler) OpenAccount(c *fiber.Ctx) error {
	var account entity.BankAccount
	if err := c.BodyParser(&account); err != nil {
		log.Printf("Failed to parse request body: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}
	if err := h.Service.OpenAccount(account); err != nil {
		log.Printf("Failed to open account: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to open account"})
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "Account opened successfully"})
}

func (h *BankAccountHandler) DepositMoney(c *fiber.Ctx) error {
	id := c.Params("id")
	var req struct {
		Amount float64 `json:"amount"`
	}
	if err := c.BodyParser(&req); err != nil {
		log.Printf("Failed to parse request body: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}
	if err := h.Service.DepositMoney(id, req.Amount); err != nil {
		log.Printf("Failed to deposit money: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to deposit money"})
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "Money deposited successfully"})
}

func (h *BankAccountHandler) WithdrawMoney(c *fiber.Ctx) error {
	id := c.Params("id")
	var req struct {
		Amount float64 `json:"amount"`
	}
	if err := c.BodyParser(&req); err != nil {
		log.Printf("Failed to parse request body: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}
	if err := h.Service.WithdrawMoney(id, req.Amount); err != nil {
		log.Printf("Failed to withdraw money: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to withdraw money"})
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "Money withdrawn successfully"})
}

func (h *BankAccountHandler) CloseAccount(c *fiber.Ctx) error {
	id := c.Params("id")
	if err := h.Service.CloseAccount(id); err != nil {
		log.Printf("Failed to close account: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to close account"})
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "Account closed successfully"})
}
