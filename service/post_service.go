package service

import (
	"context"
	"errors"

	"github.com/imattrose/note-core/graph/model"
	"github.com/imattrose/note-core/middleware"
)

func (s *Service) AddPost(ctx context.Context, input model.AddPostInput) (*model.Post, error) {
	user, err := middleware.GetCurrentUserFromCTX(ctx)

	if err != nil {
		return nil, errors.New(err.Error())
	}

	post := &model.Post{
		UserID:  user.ID,
		Content: input.Content,
		Status:  input.Status,
	}

	s.Post.CreatePost(post)

	return post, nil
}

func (s *Service) GetUserPostsByUsername(ctx context.Context, username string, input *model.GetUserPostsByUsernameInput) (*model.Posts, error) {
	_, err := middleware.GetCurrentUserFromCTX(ctx)

	if err != nil {
		return nil, errors.New(err.Error())
	}

	user, err := s.User.GetUserByUsername(username)

	if err != nil {
		return nil, errors.New("user not found")
	}

	posts, _ := s.Post.GetPostsByUserIdAndPagination(user.ID, input)

	return posts, nil
}
