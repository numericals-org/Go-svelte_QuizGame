package controllers

import (
	"First-Full-Stack/services"

	"github.com/gofiber/fiber/v2"
)

type QuizController struct {
	quizService *services.QuizService
}

func Quiz(quizeService *services.QuizService) QuizController {
	return QuizController{
		quizService: quizeService,
	}
}

func (c QuizController) GetQuizzes(ctx *fiber.Ctx) error {
	quizzes, err := c.quizService.GetQuizzes()

	if err != nil {
		return err
	}

	return ctx.JSON(quizzes)
}
