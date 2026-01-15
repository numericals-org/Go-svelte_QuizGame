package services

import (
	"First-Full-Stack/collections"
	"First-Full-Stack/entity"
)

type QuizService struct {
	quizCollection *collections.QuizCollection
}

func Quiz(quizCollection *collections.QuizCollection) *QuizService {
	return &QuizService{
		quizCollection: quizCollection,
	}
}

func (s QuizService) GetQuizzes() ([]entity.Quiz, error) {
	return s.quizCollection.GetQuizzes()
}
