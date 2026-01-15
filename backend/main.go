package main

import (
	"First-Full-Stack/collections"
	"First-Full-Stack/controllers"
	"First-Full-Stack/db"
	"First-Full-Stack/services"
	"log"

	"github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

func main() {
	app := fiber.New()
	client := db.GetMongoClient()

	app.Use(cors.New(cors.Config{
		AllowOrigins: "http://localhost:5174",
		AllowHeaders: "Origin,Content-Type,Accept",
	}))

	quizService := services.Quiz(collections.Quiz(client.Database("quizApp").Collection("quizzes")))

	qc := controllers.Quiz(quizService)

	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Hello, World!")
	})

	app.Get("/ws", websocket.New(func(c *websocket.Conn) {
		var (
			mt  int
			msg []byte
			err error
		)
		for {
			if mt, msg, err = c.ReadMessage(); err != nil {
				log.Println("read:", err)
				break
			}
			log.Printf("recv: %s", msg)

			if err = c.WriteMessage(mt, msg); err != nil {
				log.Println("write:", err)
				break
			}
		}

	}))

	app.Get("/quizzes", qc.GetQuizzes)

	log.Fatal(app.Listen(":3000"))
}
