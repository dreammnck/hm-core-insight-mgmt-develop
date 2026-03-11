package router

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/dreammnck/hivemind-common/app"
	commonfirestore "github.com/dreammnck/hivemind-common/firestore"
	"github.com/dreammnck/hivemind-common/health"
	"github.com/dreammnck/hivemind-common/httpclient"
	"github.com/dreammnck/hivemind-common/middleware"

	interviewgroup "github.com/dreammnck/hm-core-insight-mgmt-develop/app/interview-group"
	interviewgroupaccess "github.com/dreammnck/hm-core-insight-mgmt-develop/app/interview-group/access"
	interviewsession "github.com/dreammnck/hm-core-insight-mgmt-develop/app/interview-session"
	interviewsessionaccess "github.com/dreammnck/hm-core-insight-mgmt-develop/app/interview-session/access"
	"github.com/dreammnck/hm-core-insight-mgmt-develop/app/persona"
	personaaccess "github.com/dreammnck/hm-core-insight-mgmt-develop/app/persona/access"
	"github.com/dreammnck/hm-core-insight-mgmt-develop/app/report"
	reportaccess "github.com/dreammnck/hm-core-insight-mgmt-develop/app/report/access"
	"github.com/dreammnck/hm-core-insight-mgmt-develop/app/research"
	researchaccess "github.com/dreammnck/hm-core-insight-mgmt-develop/app/research/access"
	"github.com/dreammnck/hm-core-insight-mgmt-develop/config"

	"github.com/gin-gonic/gin"
)

type routeDeps struct {
	cfg        config.Config
	fs         *commonfirestore.Client
	httpClient *http.Client
}

// New constructs a gin.Engine with routes and middleware configured.
func New(cfg config.Config, version, commit string, timeoutDuration time.Duration) (*gin.Engine, func()) {
	r := gin.New()
	r.Use(gin.Recovery())

	if config.IsLocalEnv() {
		r.Use(gin.Logger())
	}

	ctx := context.Background()

	r.GET("/liveness", health.Liveness(version, commit))
	r.GET("/metrics", health.Metrics())
	r.GET("/readiness", health.Readiness())

	r.Use(
		middleware.SecurityHeaders(),
		middleware.AccessControl(cfg.AccessControl.AllowOrigin, allowedHeaders(cfg.Header.RefIDHeaderKey)),
		app.TraceContextTraceIDMiddleware(""),
		app.RefIDMiddleware(cfg.Header.RefIDHeaderKey),
		app.AutoLoggingMiddleware,
		middleware.Timeout(timeoutDuration),
		middleware.AccessLog(),
	)

	httpClient := httpclient.NewHTTPClient(app.ForwardRefIDOption)
	fs := commonfirestore.MustNewClient(ctx, newFirestoreConfig(cfg))

	deps := routeDeps{
		cfg:        cfg,
		fs:         fs,
		httpClient: httpClient,
	}

	registerResearchRoutes(r, deps)
	registerPersonaRoutes(r, deps)
	registerInterviewGroupRoutes(r, deps)
	registerInterviewSessionRoutes(r, deps)
	registerReportRoutes(r, deps)

	return r, func() {
		fs.Close()
	}
}

func newFirestoreConfig(cfg config.Config) commonfirestore.Config {
	return commonfirestore.Config{
		ProjectID:       cfg.Firestore.ProjectID,
		CredentialsJSON: []byte(cfg.Firestore.CredentialsJSON),
		DatabaseID:      cfg.Firestore.DatabaseID,
		ConnectTimeout:  cfg.Firestore.ConnectTimeout,
	}
}

func registerResearchRoutes(r *gin.Engine, deps routeDeps) {
	researchStorage := researchaccess.NewResearchStorage(deps.fs.Inner())
	flowStorage := researchaccess.NewFlowStorage(deps.fs.Inner())
	stepStorage := researchaccess.NewStepStorage(deps.fs.Inner())
	geminiClient, err := researchaccess.NewGeminiClient(context.Background(), deps.cfg.Gemini.APIKey, deps.cfg.Gemini.Model)
	if err != nil {
		panic(fmt.Sprintf("failed to create Gemini client: %v", err))
	}

	researchHandler := research.NewHandler(research.HandlerConfig{
		ResearchStorage: researchStorage,
		FlowStorage:     flowStorage,
		StepStorage:     stepStorage,
		GeminiClient:    geminiClient,
	})

	researchGroup := r.Group("/api/v1/insight/research")
	{
		researchGroup.POST("/create", researchHandler.CreateResearch)
		researchGroup.POST("/submit", researchHandler.SubmitResearch)
		researchGroup.POST("/get", researchHandler.GetResearch)
		researchGroup.POST("/list", researchHandler.ListResearch)
		researchGroup.POST("/save-stage", researchHandler.UpdateResearchStage)
		researchGroup.POST("/save-step", researchHandler.SaveAsset)
		researchGroup.POST("/resolve-next-step", researchHandler.ResolveNext)
		researchGroup.POST("/suggest-objective", researchHandler.SuggestObjective)
	}
}

func registerPersonaRoutes(r *gin.Engine, deps routeDeps) {
	personaClient := personaaccess.NewPersonaClient(deps.cfg.AgentEndpoint.BaseURL, deps.httpClient)
	personaStorage := personaaccess.NewPersonaStorage(deps.fs.Inner())
	researchReader := personaaccess.NewResearchReaderStorage(deps.fs.Inner())
	personaHandler := persona.NewHandler(persona.HandlerConfig{PersonaStorage: personaStorage, PersonaClient: personaClient, ResearchReader: researchReader})

	personaGroup := r.Group("/api/v1/insight/persona")
	{
		personaGroup.POST("/generate-persona", personaHandler.GeneratePersonas)
		personaGroup.POST("/save-persona", personaHandler.BulkCreatePersonas)
		personaGroup.POST("/list", personaHandler.ListPersonas)
		personaGroup.POST("/detail", personaHandler.GetPersona)
	}
}

func registerInterviewGroupRoutes(r *gin.Engine, deps routeDeps) {
	interviewGroupClient := interviewgroupaccess.NewInterviewGroupClient(deps.cfg.AgentEndpoint.BaseURL, deps.httpClient)
	interviewGroupStorage := interviewgroupaccess.NewInterviewGroupStorage(deps.fs.Inner())
	interviewGroupHandler := interviewgroup.NewHandler(interviewgroup.HandlerConfig{InterviewGroupStorage: interviewGroupStorage, InterviewGroupClient: interviewGroupClient})

	interviewGroupGroup := r.Group("/api/v1/insight/interview-group")
	{
		interviewGroupGroup.POST("/start", interviewGroupHandler.StartInterviewGroups)
		interviewGroupGroup.POST("/update", interviewGroupHandler.UpdateInterviewGroup)
	}
}

func registerInterviewSessionRoutes(r *gin.Engine, deps routeDeps) {
	interviewSessionClient := interviewsessionaccess.NewInterviewSessionClient(deps.cfg.AgentEndpoint.BaseURL, deps.httpClient)
	interviewSessionStorage := interviewsessionaccess.NewInterviewSessionStorage(deps.fs.Inner())
	researchStorage := interviewsessionaccess.NewResearchStorage(deps.fs.Inner())
	interviewSessionHandler := interviewsession.NewHandler(interviewsession.HandlerConfig{
		InterviewSessionStorage: interviewSessionStorage,
		InterviewSessionClient:  interviewSessionClient,
		ResearchStorage:         researchStorage,
	})

	interviewSessionGroup := r.Group("/api/v1/insight/interview-session")
	{
		interviewSessionGroup.POST("/create", interviewSessionHandler.BulkCreateInterviewSessions)
		interviewSessionGroup.POST("/start-comment", interviewSessionHandler.StartInterviewSessionComment)
		interviewSessionGroup.POST("/start-compare", interviewSessionHandler.StartInterviewSessionCompare)
		interviewSessionGroup.POST("/save", interviewSessionHandler.SaveInterviewSession)
		interviewSessionGroup.POST("/evaluate-completed", interviewSessionHandler.EvaluateCompletedInterviewSession)
		interviewSessionGroup.POST("/list", interviewSessionHandler.ListInterviewSessions)
	}
}

func registerReportRoutes(r *gin.Engine, deps routeDeps) {
	workflowClient := reportaccess.NewWorkflowClient(deps.cfg.AgentEndpoint.BaseURL, deps.httpClient)
	reportStorage := reportaccess.NewReportStorageStorage(deps.fs.Inner())
	suggestionStorage := reportaccess.NewSuggestionStorage(deps.fs.Inner())
	reportHandler := report.NewHandler(report.HandlerConfig{
		ReportStorage:     reportStorage,
		SuggestionStorage: suggestionStorage,
		WorkflowClient:    workflowClient,
	})

	reportGroup := r.Group("/api/v1/insight/report")
	{
		reportGroup.POST("/save", reportHandler.CreateReport)
		reportGroup.POST("/detail", reportHandler.GetReportByResearchId)
	}

	suggestionGroup := r.Group("/api/v1/suggestion")
	{
		suggestionGroup.POST("/save", reportHandler.SaveSuggestionHandler)
		suggestionGroup.POST("/start", reportHandler.StartSuggestionHandler)
		suggestionGroup.POST("/detail", reportHandler.GetSuggestionHandler)
	}
}

func allowedHeaders(refIDHeaderKey string) []string {
	return []string{
		"Content-Type",
		"Content-Length",
		"Accept-Encoding",
		"X-CSRF-Token",
		"Authorization",
		"accept",
		"origin",
		"Cache-Control",
		"X-Requested-With",
		refIDHeaderKey,
	}
}
