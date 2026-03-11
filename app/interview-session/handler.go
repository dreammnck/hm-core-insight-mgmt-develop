package interviewsession

import (
	"github.com/dreammnck/hm-core-insight-mgmt-develop/app/interview-session/access"
)

type HandlerConfig struct {
	InterviewSessionStorage access.InterviewSessionStorage
	InterviewSessionClient  access.InterviewSessionClient
	ResearchStorage         access.ResearchStorage
}

type handler struct {
	interviewSessionStorage access.InterviewSessionStorage
	interviewSessionClient  access.InterviewSessionClient
	researchStorage         access.ResearchStorage
}

func NewHandler(cfg HandlerConfig) *handler {
	return &handler{
		interviewSessionStorage: cfg.InterviewSessionStorage,
		interviewSessionClient:  cfg.InterviewSessionClient,
		researchStorage:         cfg.ResearchStorage,
	}
}
