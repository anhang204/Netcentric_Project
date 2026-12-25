// [SHARED BACKEND HELPER - STRICT JSON DECODING & ERROR ENVELOPE]
// Enforces defensive request parsing across all Gin HTTP handlers.
package httpjson

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/anhang204/Netcentric_Project/internal/contract"
	"github.com/gin-gonic/gin"
)

// Read decodes exactly one bounded JSON object into value.
// Security guards:
//   - MaxBytesReader(16 KB) prevents large-payload memory exhaustion / DoS
//   - DisallowUnknownFields rejects unexpected fields (e.g. forged user_id in request body)
//   - Trailing-token check ensures no extra JSON values follow the first object
func Read(c *gin.Context, value any) error {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 16*1024)
	decoder := json.NewDecoder(c.Request.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(value); err != nil {
		return err
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return errors.New("expected one JSON value")
	}
	return nil
}

// Error aborts the Gin chain with the standard {"error":{"code","message"}} JSON format.
func Error(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, contract.ErrorResponse{
		Error: contract.ErrorDetail{Code: code, Message: message},
	})
}
