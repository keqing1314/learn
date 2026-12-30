package news

type Handler struct {
	Serv *Service
}

func NewHandler(serv *Service) *Handler {
	return &Handler{Serv: serv}
}
