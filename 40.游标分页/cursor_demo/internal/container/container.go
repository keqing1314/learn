package container

import "learn/cursor/internal/news"

type Container struct {
	News *news.Handler
}

func New(news *news.Handler) *Container {
	return &Container{News: news}
}
