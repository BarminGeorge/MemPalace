package api

import (
	"encoding/json"
	"errors"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

type CreateRoundRequest struct {
	Type        string `json:"type" binding:"required,oneof=numbers colors cards"`
	Length      int    `json:"length" binding:"required,min=3,max=15"`
	MemorizeSec int    `json:"memorize_sec" binding:"required,min=3,max=120"`
}

func (r *CreateRoundRequest) Bind(c *gin.Context) error {
	if err := decodeStrict(c, r); err != nil {
		return err
	}
	if err := binding.Validator.ValidateStruct(r); err != nil {
		return errors.New(createValidationMessage(err))
	}
	return nil
}

func createValidationMessage(err error) string {
	var errs validator.ValidationErrors
	if errors.As(err, &errs) {
		for _, fe := range errs {
			switch fe.Field() {
			case "Type":
				return "type must be numbers|colors|cards"
			case "Length":
				return "length must be 3..15"
			case "MemorizeSec":
				return "memorize_sec must be 3..120"
			}
		}
	}
	return "invalid JSON body"
}

type CheckRequest struct {
	Answer []string `json:"answer" binding:"required"`
}

func (r *CheckRequest) Bind(c *gin.Context) error {
	if err := decodeStrict(c, r); err != nil {
		return err
	}
	if err := binding.Validator.ValidateStruct(r); err != nil {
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
