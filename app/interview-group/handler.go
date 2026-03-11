package interviewgroup

import "github.com/dreammnck/hm-core-insight-mgmt-develop/app/interview-group/access"

type HandlerConfig struct {
	InterviewGroupStorage access.InterviewGroupStorage
	InterviewGroupClient  access.InterviewGroupClient
}

type handler struct {
	interviewGroupStorage access.InterviewGroupStorage
	interviewGroupClient  access.InterviewGroupClient
}

func NewHandler(cfg HandlerConfig) *handler {
	return &handler{
		interviewGroupStorage: cfg.InterviewGroupStorage,
		interviewGroupClient:  cfg.InterviewGroupClient,
	}
}
