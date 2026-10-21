package lead

import (
	"github.com/Camuenga/golang-projects/go-fiber-crm-basic/database"
	"github.com/gofiber/fiber/v3"
	_ "gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type Lead struct {
	gorm.Model
	Name    string `json:"name"`
	Company string `json:"company"`
	Email   string `json:"email"`
	Phone   int    `json:"phone"`
}

func GetLead(ctx fiber.Ctx) {
	id := ctx.Params("id")
	db := database.DBConn
	var lead Lead
	db.Find(&lead, id)
	ctx.JSON(lead)

}
func GetLeads(ctx fiber.Ctx) {
	db := database.DBConn
	var leads []Lead
	db.Find(&leads)
	ctx.JSON(&leads)
}
func NewLead(ctx fiber.Ctx) {
	db := database.DBConn
	lead := new(Lead)
	if err := ctx.Bind().Body(&lead); err != nil {
		ctx.Status(400).SendString(err.Error())
		return
	}
	db.Create(&lead)
	ctx.JSON(lead)
}
func DeleteLead(ctx fiber.Ctx) {
	id := ctx.Params("id")
	db := database.DBConn
	var lead Lead
	db.First(&lead, id)
	if lead.Name == "" {
		ctx.Status(500).SendString("No lead found with ID")
		return
	}
	db.Delete(&lead)
	ctx.SendString("Lead successully Deleted")
}
