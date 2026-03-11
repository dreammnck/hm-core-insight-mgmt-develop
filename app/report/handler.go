package report

import (
	"github.com/dreammnck/hm-core-insight-mgmt-develop/app/report/access"
)

type HandlerConfig struct {
	ReportStorage     access.ReportStorage
	SuggestionStorage access.SuggestionStorage
	WorkflowClient    access.WorkflowClient
}

type handler struct {
	reportStorage     access.ReportStorage
	suggestionStorage access.SuggestionStorage
	workflowClient    access.WorkflowClient
}

func NewHandler(cfgs HandlerConfig) *handler {

	return &handler{
		reportStorage:     cfgs.ReportStorage,
		suggestionStorage: cfgs.SuggestionStorage,
		workflowClient:    cfgs.WorkflowClient,
	}
}
