package user

type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) List() ([]UserVo, error) {
	return []UserVo{
		{
			Username: "刻晴",
			Addr:     "璃月港步行街101号",
			Email:    "keqing@liyue.com",
			Birthday: "2002-11-14",
		},
		{
			Username: "芙芙",
			Addr:     "审判庭广场街街101号",
			Email:    "fufu@fengdan.com",
			Birthday: "2003-10-12",
		},
		{
			Username: "安娜塔斯夏",
			Addr:     "至东宫廷",
			Email:    "anna@zhidong.com",
			Birthday: "1995-12-04",
		},
	}, nil
}
