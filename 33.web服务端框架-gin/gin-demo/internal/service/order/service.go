package order

type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) List() ([]Order, error) {
	list := make([]Order, 3)
	list = append(list, Order{
		ID:   "genshin_impact202612211032",
		Addr: "璃月港步行街101号",
		City: "璃月港",
	})
	list = append(list, Order{
		ID:   "genshin_impact202612211033",
		Addr: "审判庭广场街101号",
		City: "枫丹",
	})
	list = append(list, Order{
		ID:   "genshin_impact202612211034",
		Addr: "至东宫庭",
		City: "至东",
	})

	return list, nil
}
