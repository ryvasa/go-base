package handler

type Handlers struct {
	UserHandler UserHandlerInterface
	AuthHandler AuthHandlerInterface
}

func NewHandlers(
	userHandler UserHandlerInterface,
	authHandler AuthHandlerInterface,

) *Handlers {
	return &Handlers{
		UserHandler: userHandler,
		AuthHandler: authHandler,
	}
}
