package api

import (
	"encoding/json"
	"errors"

	"github.com/gin-gonic/gin"

	"mempalace/internal/domain"
)

// CreateRoundRequest mirrors the JSON body. Range validation is manual
// (not struct tags) because the ranges come from runtime config.
type CreateRoundRequest struct {
	Type        string `json:"type"`
	Length      int    `json:"length"`
	MemorizeSec int    `json:"memorize_sec"`
}

func (r *CreateRoundRequest) Bind(c *gin.Context, limits domain.Limits) error {
	if err := decodeStrict(c, r); err != nil {
		return err
	}
	if err := domain.Type(r.Type).Validate(); err != nil {
		return err
	}
	if err := limits.ValidateLength(r.Length); err != nil {
		return err
	}
	if err := limits.ValidateMemorizeSec(r.MemorizeSec); err != nil {
		return err
	}
	return nil
}

type CheckRequest struct {
	Answer []string `json:"answer"`
}

func (r *CheckRequest) Bind(c *gin.Context) error {
	if err := decodeStrict(c, r); err != nil {
		return err
	}
	if len(r.Answer) == 0 {
		return errors.New("answer must be an array")
	}
	return nil
}

func decodeStrict(c *gin.Context, value any) error {
	decoder := json.NewDecoder(c.Request.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(value); err != nil {
		return errors.New("invalid JSON body")
	}
	return nil
}
