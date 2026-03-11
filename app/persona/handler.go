package persona

import "github.com/dreammnck/hm-core-insight-mgmt-develop/app/persona/access"

type HandlerConfig struct {
	PersonaStorage access.PersonaStorage
	PersonaClient  access.PersonaClient

	ResearchReader access.ResearchReader
}

type handler struct {
	personaStorage access.PersonaStorage
	personaClient  access.PersonaClient

	researchReader access.ResearchReader
}

func NewHandler(cfg HandlerConfig) *handler {
	return &handler{
		personaStorage: cfg.PersonaStorage,
		personaClient:  cfg.PersonaClient,
		researchReader: cfg.ResearchReader,
	}
}
