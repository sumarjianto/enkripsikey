package controllers

import (
	"net/http"
	"regexp"
	"strings"

	"github.com/enkripsikey/backend/utils"
	"github.com/gin-gonic/gin"
)

type MaskRequest struct {
	Data string `json:"data" binding:"required"`
	Type string `json:"type" binding:"required"` // credit_card, email, phone, nik, name, custom
	// Custom masking options
	ShowFirst int    `json:"show_first,omitempty"` // chars to show at start (for custom)
	ShowLast  int    `json:"show_last,omitempty"`  // chars to show at end (for custom)
	MaskChar  string `json:"mask_char,omitempty"`  // masking character (default: *)
}

type MaskBatchRequest struct {
	Items []MaskRequest `json:"items" binding:"required"`
}

type MaskResult struct {
	Original string `json:"original"`
	Masked   string `json:"masked"`
	Type     string `json:"type"`
}

func maskChar(req MaskRequest) string {
	if req.MaskChar != "" {
		return req.MaskChar
	}
	return "*"
}

// maskCreditCard: 4111-2222-3333-4444 → ****-****-****-4444
func maskCreditCard(data string, mc string) string {
	// Remove all non-digit chars
	digits := regexp.MustCompile(`\d`).FindAllString(data, -1)
	if len(digits) < 4 {
		return strings.Repeat(mc, len(data))
	}

	// Detect separator
	sep := ""
	if strings.Contains(data, "-") {
		sep = "-"
	} else if strings.Contains(data, " ") {
		sep = " "
	}

	lastFour := strings.Join(digits[len(digits)-4:], "")
	maskedCount := len(digits) - 4

	if sep != "" {
		// Reconstruct with separator in groups of 4
		groups := []string{}
		maskedDigits := strings.Repeat(mc, maskedCount) + lastFour
		for i := 0; i < len(maskedDigits); i += 4 {
			end := i + 4
			if end > len(maskedDigits) {
				end = len(maskedDigits)
			}
			groups = append(groups, maskedDigits[i:end])
		}
		return strings.Join(groups, sep)
	}

	return strings.Repeat(mc, maskedCount) + lastFour
}

// maskEmail: sumar@gmail.com → s****@gmail.com
func maskEmail(data string, mc string) string {
	parts := strings.SplitN(data, "@", 2)
	if len(parts) != 2 {
		return strings.Repeat(mc, len(data))
	}

	local := parts[0]
	domain := parts[1]

	if len(local) <= 1 {
		return local + strings.Repeat(mc, 4) + "@" + domain
	}

	return string(local[0]) + strings.Repeat(mc, len(local)-1) + "@" + domain
}

// maskPhone: 081234567890 → 0812****7890
func maskPhone(data string, mc string) string {
	digits := regexp.MustCompile(`\d`).FindAllString(data, -1)
	if len(digits) < 8 {
		return strings.Repeat(mc, len(data))
	}

	showFirst := 4
	showLast := 4
	if len(digits) <= 8 {
		showFirst = 2
		showLast = 2
	}

	first := strings.Join(digits[:showFirst], "")
	last := strings.Join(digits[len(digits)-showLast:], "")
	masked := strings.Repeat(mc, len(digits)-showFirst-showLast)

	return first + masked + last
}

// maskNIK: 3201234567890001 → 320123******0001
func maskNIK(data string, mc string) string {
	digits := regexp.MustCompile(`\d`).FindAllString(data, -1)
	if len(digits) < 10 {
		return strings.Repeat(mc, len(data))
	}

	first := strings.Join(digits[:6], "")
	last := strings.Join(digits[len(digits)-4:], "")
	masked := strings.Repeat(mc, len(digits)-10)

	return first + masked + last
}

// maskName: Sumarjianto → S********o
func maskName(data string, mc string) string {
	if len(data) <= 2 {
		return strings.Repeat(mc, len(data))
	}
	return string(data[0]) + strings.Repeat(mc, len(data)-2) + string(data[len(data)-1])
}

// maskCustom: configurable show_first and show_last
func maskCustom(data string, mc string, showFirst, showLast int) string {
	if showFirst+showLast >= len(data) {
		return data // nothing to mask
	}

	first := data[:showFirst]
	last := ""
	if showLast > 0 {
		last = data[len(data)-showLast:]
	}
	masked := strings.Repeat(mc, len(data)-showFirst-showLast)

	return first + masked + last
}

func applyMask(req MaskRequest) string {
	mc := maskChar(req)

	switch req.Type {
	case "credit_card":
		return maskCreditCard(req.Data, mc)
	case "email":
		return maskEmail(req.Data, mc)
	case "phone":
		return maskPhone(req.Data, mc)
	case "nik":
		return maskNIK(req.Data, mc)
	case "name":
		return maskName(req.Data, mc)
	case "custom":
		showFirst := req.ShowFirst
		showLast := req.ShowLast
		if showFirst == 0 && showLast == 0 {
			showFirst = 2
			showLast = 2
		}
		return maskCustom(req.Data, mc, showFirst, showLast)
	default:
		// Default: show first 2 and last 2
		return maskCustom(req.Data, mc, 2, 2)
	}
}

// Mask handles single data masking
func Mask(c *gin.Context) {
	var req MaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}

	masked := applyMask(req)

	userID, _ := c.Get("user_id")
	var uid uint
	if userID != nil {
		uid = userID.(uint)
	}
	utils.LogAudit(uid, "mask", req.Type, c.ClientIP())

	c.JSON(http.StatusOK, gin.H{
		"success":  true,
		"original": req.Data,
		"masked":   masked,
		"type":     req.Type,
	})
}

// MaskBatch handles bulk data masking
func MaskBatch(c *gin.Context) {
	var req MaskBatchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}

	results := make([]MaskResult, len(req.Items))
	for i, item := range req.Items {
		results[i] = MaskResult{
			Original: item.Data,
			Masked:   applyMask(item),
			Type:     item.Type,
		}
	}

	userID, _ := c.Get("user_id")
	var uid uint
	if userID != nil {
		uid = userID.(uint)
	}
	utils.LogAudit(uid, "mask-batch", "multiple", c.ClientIP())

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    results,
		"count":   len(results),
	})
}
