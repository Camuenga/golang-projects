package main

import (
	"context"
	"fmt"
	"github.com/gofiber/fiber/v3"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"log"
	"time"
)

type MongoInstance struct {
	Client *mongo.Client
	Db     *mongo.Database
}

var mg MongoInstance

const dbName = "fiber-hrms"
const mongoURI = "mongodb://localhost:27017/" + dbName

type Employee struct {
	ID     bson.ObjectID `json:"ID" bson:"_id,omitempty"`
	Name   string        `json:"Name" bson:"Name"`
	Salary float64       `json:"Salary" bson:"Salary"`
	Age    uint64        `json:"Age" bson:"Age"`
}

func Connect() error {

	client, err := mongo.Connect(options.Client().ApplyURI(mongoURI))

	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := client.Ping(ctx, nil); err != nil {
		log.Fatal(err)
	}

	log.Println("MongoDB connected successfully")

	db := client.Database(dbName)
	mg = MongoInstance{
		Client: client,
		Db:     db,
	}
	return nil
}

func main() {

	if err := Connect(); err != nil {
		log.Fatal(err)
	}

	app := fiber.New()

	app.Get("/employee", func(c fiber.Ctx) error {
		query := bson.D{{}}
		cursor, err := mg.Db.Collection("employees").Find(c.Context(), query)
		if err != nil {
			return c.Status(500).SendString(err.Error())
		}
		var employees = make([]Employee, 0)
		if err := cursor.All(c.Context(), &employees); err != nil {
			return c.Status(500).SendString(err.Error())
		}
		return c.JSON(employees)
	})

	app.Post("/employee", func(c fiber.Ctx) error {

		collection := mg.Db.Collection("employees")

		employee := new(Employee)

		// Bind JSON request body
		if err := c.Bind().Body(employee); err != nil {
			return c.Status(400).JSON(fiber.Map{
				"error": err.Error(),
			})
		}

		// Insert employee into MongoDB
		insertionResult, err := collection.InsertOne(c.Context(), employee)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{
				"error": err.Error(),
			})
		}

		// Assign generated MongoDB ID
		employee.ID = insertionResult.InsertedID.(bson.ObjectID)
		return c.Status(201).JSON(employee)
	})
	app.Put("/employee/:id", func(c fiber.Ctx) error {
		idParam := c.Params("id")

		employeeID, err := bson.ObjectIDFromHex(idParam)

		if err != nil {
			return c.SendString("400")
		}
		employee := new(Employee)
		if err := c.Bind().Body(employee); err != nil {
			fmt.Println("Binding error:", err)
			fmt.Println("Request body:", string(c.Body()))
			return c.Status(400).JSON(fiber.Map{
				"error": err.Error(),
			})
		}
		query := bson.D{{Key: "_id", Value: employeeID}}
		update := bson.D{
			{Key: "$set",
				Value: bson.D{
					{Key: "Name", Value: employee.Name},
					{Key: "Age", Value: employee.Age},
					{Key: "Salary", Value: employee.Salary},
				},
			},
		}

		err = mg.Db.Collection("employees").FindOneAndUpdate(c.Context(), query, update).Err()
		if err != nil {
			if err == mongo.ErrNoDocuments {
				return c.SendStatus(400)
			}
			return c.SendStatus(500)
		}
		employee.ID = employeeID
		return c.Status(200).JSON(employee)
	})

	app.Delete("/employee/:id", func(c fiber.Ctx) error {
		employeeID, err := bson.ObjectIDFromHex(
			c.Params("id"),
		)
		if err != nil {
			return c.SendStatus(400)
		}
		query := bson.D{{Key: "_id", Value: employeeID}}
		result, err := mg.Db.Collection("employees").DeleteOne(c.Context(), &query)
		if err != nil {
			return c.SendStatus(500)
		}

		if result.DeletedCount < 1 {
			return c.SendStatus(404)
		}

		return c.Status(200).JSON("record deleted")

	})
	app.Delete("/employees", func(c fiber.Ctx) error {

		result, err := mg.Db.Collection("employees").DeleteMany(
			c.Context(),
			bson.D{},
		)

		if err != nil {
			return c.SendStatus(500)
		}

		if result.DeletedCount == 0 {
			return c.Status(404).JSON(fiber.Map{
				"message": "No employees found",
			})
		}

		return c.Status(200).JSON(fiber.Map{
			"message":       "All employees deleted successfully",
			"deleted_count": result.DeletedCount,
		})
	})
	log.Fatal(app.Listen(":3000"))
}
