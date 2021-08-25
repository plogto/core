package service

import (
	"context"
	"fmt"

	"github.com/imattrose/note-core/database"
	"github.com/imattrose/note-core/graph/model"
)

type Service struct {
	User     database.User
	Password database.Password
	Post     database.Post
	Follower database.Follower
}

func New(service Service) *Service {
	return &Service{
		User:     service.User,
		Password: service.Password,
		Post:     service.Post,
		Follower: service.Follower,
	}
}

func (s *Service) Test(ctx context.Context, input model.TestInput) (*model.Test, error) {
	panic(fmt.Errorf("not implemented"))
}
