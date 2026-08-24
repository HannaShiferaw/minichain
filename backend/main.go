package main

import (
	"fmt"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

type Shipment struct {
	ID                string  `json:"id"`
	FarmerName        string  `json:"farmerName"`
	ExporterName      string  `json:"exporterName"`
	Destination       string  `json:"destination"`
	CropType          string  `json:"cropType"`
	QuantityKg        int     `json:"quantityKg"`
	ValueUSD          float64 `json:"valueUSD"`
	Status            string  `json:"status"`
	BankApprovalState string  `json:"bankApprovalState"`
}

var shipments = []Shipment{
	{
		ID:                "shipment-001",
		FarmerName:        "Amina Farms",
		ExporterName:      "GreenExport Ltd",
		Destination:       "Dubai",
		CropType:          "Coffee",
		QuantityKg:        500,
		ValueUSD:          2400,
		Status:            "READY_FOR_EXPORT",
		BankApprovalState: "PENDING",
	},
	{
		ID:                "shipment-002",
		FarmerName:        "Kiboko Growers",
		ExporterName:      "EastPort Exports",
		Destination:       "Riyadh",
		CropType:          "Tea",
		QuantityKg:        700,
		ValueUSD:          3800,
		Status:            "INSPECTED",
		BankApprovalState: "APPROVED",
	},
}

func main() {
	app := fiber.New()
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowHeaders: "Origin, Content-Type, Accept",
		AllowMethods: "GET, POST, PUT, DELETE, OPTIONS",
	}))

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok", "service": "minichain-backend"})
	})

	app.Get("/api/shipments", func(c *fiber.Ctx) error {
		return c.JSON(shipments)
	})

	app.Post("/api/shipments", func(c *fiber.Ctx) error {
		var req Shipment
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid payload"})
		}

		if strings.TrimSpace(req.ID) == "" || strings.TrimSpace(req.FarmerName) == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "shipment id and farmer name are required"})
		}

		for _, s := range shipments {
			if s.ID == req.ID {
				return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": "shipment already exists"})
			}
		}

		req.Status = "CREATED"
		req.BankApprovalState = "PENDING"
		shipments = append([]Shipment{req}, shipments...)

		return c.Status(fiber.StatusCreated).JSON(req)
	})

	app.Post("/api/shipments/:id/approve", func(c *fiber.Ctx) error {
		id := c.Params("id")
		for i := range shipments {
			if shipments[i].ID == id {
				shipments[i].BankApprovalState = "APPROVED"
				shipments[i].Status = "BANK_APPROVED"
				return c.JSON(shipments[i])
			}
		}
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "shipment not found"})
	})

	app.Post("/api/shipments/:id/reject", func(c *fiber.Ctx) error {
		id := c.Params("id")
		for i := range shipments {
			if shipments[i].ID == id {
				shipments[i].BankApprovalState = "REJECTED"
				shipments[i].Status = "BANK_REJECTED"
				return c.JSON(shipments[i])
			}
		}
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "shipment not found"})
	})

	app.Get("/api/shipments/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")
		for _, s := range shipments {
			if s.ID == id {
				return c.JSON(s)
			}
		}
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "shipment not found"})
	})

	port := 8080
	address := fmt.Sprintf(":%d", port)
	if err := app.Listen(address); err != nil {
		panic(err)
	}
}
