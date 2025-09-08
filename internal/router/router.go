package router

import (
	"database/sql"

	_ "github.com/go-sql-driver/mysql"
	"github.com/gofiber/fiber/v2"
)

type CartRequest struct {
	Sku string `json:"sku"`
	Qty int    `json:"qty"`
}

func CartStore(db *sql.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {

		var req CartRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Geçersiz istek"})
		}

		if req.Sku == "" {
			return c.JSON(fiber.Map{"success": false, "message": "Lütfen bir ürün seçiniz."})
		}
		if req.Qty < 1 {
			return c.JSON(fiber.Map{"success": false, "message": "En az 1 adet seçmeniz gerekiyor"})
		}

		var id int
		err := db.QueryRow("SELECT id FROM products WHERE sku=? LIMIT 1", req.Sku).Scan(&id)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "message": "Ürün bulunamadı"})
		}

		err = db.QueryRow("SELECT id FROM products WHERE sku=? AND stock_qty >=? LIMIT 1", req.Sku, req.Qty).Scan(&id)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "message": "Yetersiz Stok"})
		}

		return c.JSON(fiber.Map{"success": true, "message": "Başarıyla eklendi.", "sku": req.Sku, "qty": req.Qty})
	}
}

func SetupRoutes(app *fiber.App, db *sql.DB) {
	api := app.Group("/api")
	cart := api.Group("/cart")

	cart.Post("", CartStore(db))
}
