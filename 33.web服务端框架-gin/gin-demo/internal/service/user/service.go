package user

import (
	"errors"
	"log"
)

type Service struct {
	list []UserVo
}

func NewService() *Service {
	return &Service{}
}

func (s *Service) List() ([]UserVo, error) {
	return s.list, nil
}

var ErrEmailUsed = errors.New("当前email已经被使用了")

func (s *Service) Add(userInfo UserVo) error {
	log.Printf("请求负载:%+v", userInfo)
	for _, u := range s.list {
		if userInfo.Email == u.Email {
			return ErrEmailUsed
		}
	}
	s.list = append(s.list, userInfo)
	return nil
}

func (s *Service) GetByUsername(useranem string) UserVo {
	for _, u := range s.list {
		if u.Username == useranem {
			return u
		}
	}

	return UserVo{}
}

func (s *Service) Remove(email string) {
	for i, u := range s.list {
		if u.Email == email {
			s.list = append(s.list[:i], s.list[i+1:]...)
		}
	}
}
