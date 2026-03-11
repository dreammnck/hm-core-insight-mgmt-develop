package interviewsession

import (
	"net/http"
	"time"

	"github.com/dreammnck/hivemind-common/app"
	"github.com/dreammnck/hivemind-common/wrapper"

	"github.com/gin-gonic/gin"
)

type (
	ListInterviewSessionsRequest struct {
		InsightResearchID string `json:"insightResearchId" binding:"required,uuid"`
	}

	ListInterviewSessionsResponse struct {
		InterviewSessions []InterviewSessionDetail `json:"interviewSessions"`
	}

	InterviewSessionDetail struct {
		InterviewSessionID string    `json:"interviewSessionId"`
		InterviewGroupID   string    `json:"interviewGroupId"`
		PersonaID          string    `json:"personaId"`
		InsightResearchID  string    `json:"insightResearchId"`
		Status             string    `json:"status"`
		SampleProfile      Persona   `json:"sampleProfile"`
		Result             any       `json:"result"`
		CreatedAt          time.Time `json:"createdAt"`
		UpdatedAt          time.Time `json:"updatedAt"`
	}
)

func (h *handler) ListInterviewSessions(c *gin.Context) {
	ctx := c.Request.Context()

	var req ListInterviewSessionsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[ListInterviewSessionsResponse]{
			HTTPStatus: http.StatusBadRequest,
			Code:       app.CodeBadRequest,
			Message:    app.MessageBadRequest,
			Err:        err,
		})
		return
	}

	interviewSessions, err := h.interviewSessionStorage.ListInterviewSessionsByInsightResearchID(ctx, req.InsightResearchID)
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[ListInterviewSessionsResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			Err:        err,
		})
		return
	}

	interviewSessionDetails := make([]InterviewSessionDetail, 0, len(interviewSessions))
	for _, session := range interviewSessions {
		interviewSessionDetails = append(interviewSessionDetails, InterviewSessionDetail{
			InterviewSessionID: session.InterviewSessionID,
			InterviewGroupID:   session.InterviewGroupID,
			PersonaID:          session.PersonaID,
			InsightResearchID:  session.InsightResearchID,
			Status:             session.Status,
			SampleProfile: Persona{
				PersonaName:    session.SampleProfile.PersonaName,
				Age:            session.SampleProfile.Age,
				Gender:         session.SampleProfile.Gender,
				Occupation:     session.SampleProfile.Occupation,
				EducationLevel: session.SampleProfile.EducationLevel,
				SalaryRange:    session.SampleProfile.SalaryRange,
				PersonalityProfile: PersonalityProfile{
					BigFiveScores: BigFiveScores{
						Openness:          session.SampleProfile.PersonalityProfile.BigFiveScores.Openness,
						Conscientiousness: session.SampleProfile.PersonalityProfile.BigFiveScores.Conscientiousness,
						Extraversion:      session.SampleProfile.PersonalityProfile.BigFiveScores.Extraversion,
						Agreeableness:     session.SampleProfile.PersonalityProfile.BigFiveScores.Agreeableness,
						Neuroticism:       session.SampleProfile.PersonalityProfile.BigFiveScores.Neuroticism,
					},
					PersonalityExplanation: session.SampleProfile.PersonalityProfile.PersonalityExplanation,
				},
				PersonaSummary:         session.SampleProfile.PersonaSummary,
				Goals:                  session.SampleProfile.Goals,
				FrustrationsPainPoints: session.SampleProfile.FrustrationsPainPoints,
				Behaviors:              session.SampleProfile.Behaviors,
				ImageKey:               session.SampleProfile.ImageKey,
			},
			Result:    session.RawResultResponse,
			CreatedAt: session.CreatedAt,
			UpdatedAt: session.UpdatedAt,
		})
	}

	wrapper.Respond(c, wrapper.ResponseOption[ListInterviewSessionsResponse]{
		HTTPStatus: http.StatusOK,
		Code:       app.CodeSuccess,
		Message:    app.MessageSuccess,
		Data: &ListInterviewSessionsResponse{
			InterviewSessions: interviewSessionDetails,
		},
	})
}
