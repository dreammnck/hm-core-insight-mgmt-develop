package interviewsession

import (
	"net/http"

	"github.com/dreammnck/hivemind-common/app"
	"github.com/dreammnck/hivemind-common/wrapper"
	"github.com/dreammnck/hm-core-insight-mgmt-develop/app/interview-session/access"

	"github.com/gin-gonic/gin"
)

type BulkCreateInterviewSessionsRequest struct {
	InterviewGroupID  string `json:"interviewGroupID" binding:"required"`
	PersonaID         string `json:"personaID" binding:"required"`
	InsightResearchID string `json:"insightResearchID" binding:"required"`
	Output            Output `json:"output" binding:"required"`
}

type Output struct {
	Personas []Persona `json:"personas" binding:"required"`
}

type Persona struct {
	PersonaName            string             `json:"personaName"`
	Age                    int                `json:"age"`
	Gender                 string             `json:"gender"`
	Occupation             string             `json:"occupation"`
	EducationLevel         string             `json:"educationLevel"`
	SalaryRange            string             `json:"salaryRange"`
	PersonalityProfile     PersonalityProfile `json:"personalityProfile"`
	PersonaSummary         string             `json:"personaSummary"`
	Goals                  []string           `json:"goals"`
	FrustrationsPainPoints []string           `json:"frustrationsPainPoints"`
	Behaviors              []string           `json:"behaviors"`
	ImageKey               string             `json:"imageKey"`
}

type PersonalityProfile struct {
	BigFiveScores          BigFiveScores `json:"bigFiveScores"`
	PersonalityExplanation string        `json:"personalityExplanation"`
}
type BigFiveScores struct {
	Openness          int `json:"openness"`
	Conscientiousness int `json:"conscientiousness"`
	Extraversion      int `json:"extraversion"`
	Agreeableness     int `json:"agreeableness"`
	Neuroticism       int `json:"neuroticism"`
}

type BulkCreateInterviewSessionsResponse struct {
	SessionIDs []string `json:"sessionIDs"`
}

func (h *handler) BulkCreateInterviewSessions(c *gin.Context) {

	ctx := c.Request.Context()

	var req BulkCreateInterviewSessionsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[BulkCreateInterviewSessionsResponse]{
			HTTPStatus: http.StatusBadRequest,
			Code:       app.CodeBadRequest,
			Message:    app.MessageBadRequest,
			Err:        err,
		})
		return
	}

	var interviewSessions []access.InterviewSession
	for _, p := range req.Output.Personas {
		interviewSessions = append(interviewSessions, access.InterviewSession{
			InterviewGroupID:  req.InterviewGroupID,
			PersonaID:         req.PersonaID,
			InsightResearchID: req.InsightResearchID,
			SampleProfile: access.Persona{
				PersonaName:    p.PersonaName,
				Age:            p.Age,
				Gender:         p.Gender,
				Occupation:     p.Occupation,
				EducationLevel: p.EducationLevel,
				SalaryRange:    p.SalaryRange,
				PersonalityProfile: access.PersonalityProfile{
					BigFiveScores: access.BigFiveScores{
						Openness:          p.PersonalityProfile.BigFiveScores.Openness,
						Conscientiousness: p.PersonalityProfile.BigFiveScores.Conscientiousness,
						Extraversion:      p.PersonalityProfile.BigFiveScores.Extraversion,
						Agreeableness:     p.PersonalityProfile.BigFiveScores.Agreeableness,
						Neuroticism:       p.PersonalityProfile.BigFiveScores.Neuroticism,
					},
					PersonalityExplanation: p.PersonalityProfile.PersonalityExplanation,
				},
				PersonaSummary:         p.PersonaSummary,
				Goals:                  p.Goals,
				FrustrationsPainPoints: p.FrustrationsPainPoints,
				Behaviors:              p.Behaviors,
				ImageKey:               p.ImageKey,
			},
		})
	}

	interviewSessionIds, err := h.interviewSessionStorage.BulkCreateInterviewSessions(ctx, interviewSessions)
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[BulkCreateInterviewSessionsResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,

			TraceID: req.InsightResearchID,
			Err:     err,
		})
		return
	}

	wrapper.Respond(c, wrapper.ResponseOption[BulkCreateInterviewSessionsResponse]{
		HTTPStatus: http.StatusOK,
		Code:       app.CodeSuccess,
		Message:    app.MessageSuccess,
		Data: &BulkCreateInterviewSessionsResponse{
			SessionIDs: interviewSessionIds,
		},

		TraceID: req.InsightResearchID,
	})

}
