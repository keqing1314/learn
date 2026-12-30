package container

import "github.com/keqing1314/mews/internal/news"

type Container struct {
	News *news.Handler
}

func New(news *news.Handler) *Container {
	return &Container{News: news}
}
