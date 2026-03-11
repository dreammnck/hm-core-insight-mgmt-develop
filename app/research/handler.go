package research

import "github.com/dreammnck/hm-core-insight-mgmt-develop/app/research/access"

type HandlerConfig struct {
	ResearchStorage access.ResearchStorage
	FlowStorage     access.FlowStorage
	StepStorage     access.StepStorage
	GeminiClient    access.GeminiClient
}

type handler struct {
	researchStorage access.ResearchStorage
	flowStorage     access.FlowStorage
	stepStorage     access.StepStorage
	geminiClient    access.GeminiClient
}

func NewHandler(cfg HandlerConfig) *handler {
	return &handler{
		researchStorage: cfg.ResearchStorage,
		flowStorage:     cfg.FlowStorage,
		stepStorage:     cfg.StepStorage,
		geminiClient:    cfg.GeminiClient,
	}
}
