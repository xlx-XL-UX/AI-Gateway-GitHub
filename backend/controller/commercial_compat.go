package controller

import (
	"net/http"
	"sort"
	"strconv"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/gin-gonic/gin"
)

type commercialUsagePoint struct {
	Timestamp int64 `json:"timestamp"`
	Tokens    int   `json:"tokens"`
	Quota     int   `json:"quota"`
	Requests  int   `json:"requests"`
}

func quotaAsUSD(quota int) float64 {
	if common.QuotaPerUnit <= 0 {
		return 0
	}
	return float64(quota) / common.QuotaPerUnit
}

func optionalUnixQuery(c *gin.Context, name string) (int64, bool, error) {
	raw := c.Query(name)
	if raw == "" {
		return 0, false, nil
	}
	value, err := strconv.ParseInt(raw, 10, 64)
	return value, true, err
}

// GetCommercialUserProfile provides a stable response for the standalone
// commercial frontend while keeping New API's existing /api/user/self intact.
func GetCommercialUserProfile(c *gin.Context) {
	user, err := model.GetUserById(c.GetInt("id"), false)
	if err != nil {
		common.ApiError(c, err)
		return
	}

	remainingQuota, err := model.GetUserQuota(user.Id, false)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	usedQuota, err := model.GetUserUsedQuota(user.Id)
	if err != nil {
		common.ApiError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data": gin.H{
			"id":                user.Id,
			"username":          user.Username,
			"display_name":      user.DisplayName,
			"email":             user.Email,
			"role":              user.Role,
			"status":            user.Status,
			"group":             user.Group,
			"quota":             remainingQuota,
			"remaining_quota":   remainingQuota,
			"used_quota":        usedQuota,
			"balance_usd":       quotaAsUSD(remainingQuota),
			"used_usd":          quotaAsUSD(usedQuota),
			"request_count":     user.RequestCount,
			"aff_code":          user.AffCode,
			"aff_count":         user.AffCount,
			"aff_quota":         user.AffQuota,
			"aff_history_quota": user.AffHistoryQuota,
			"created_at":        user.CreatedAt,
			"last_login_at":     user.LastLoginAt,
		},
	})
}

// GetCommercialUserUsage returns account totals plus an hourly usage series.
// start_timestamp and end_timestamp are optional and default to the last 7 days.
func GetCommercialUserUsage(c *gin.Context) {
	userID := c.GetInt("id")
	endTime := time.Now().Unix()
	startTime := endTime - 7*24*60*60

	if value, ok, err := optionalUnixQuery(c, "start_timestamp"); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "invalid start_timestamp"})
		return
	} else if ok {
		startTime = value
	}
	if value, ok, err := optionalUnixQuery(c, "end_timestamp"); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "invalid end_timestamp"})
		return
	} else if ok {
		endTime = value
	}
	if startTime > endTime || endTime-startTime > 31*24*60*60 {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "usage time range must be valid and no longer than 31 days",
		})
		return
	}

	remainingQuota, err := model.GetUserQuota(userID, false)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	usedQuota, err := model.GetUserUsedQuota(userID)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	points, err := model.GetQuotaDataByUserId(userID, startTime, endTime)
	if err != nil {
		common.ApiError(c, err)
		return
	}

	seriesByHour := make(map[int64]*commercialUsagePoint)
	for _, point := range points {
		item, exists := seriesByHour[point.CreatedAt]
		if !exists {
			item = &commercialUsagePoint{Timestamp: point.CreatedAt}
			seriesByHour[point.CreatedAt] = item
		}
		item.Tokens += point.TokenUsed
		item.Quota += point.Quota
		item.Requests += point.Count
	}

	series := make([]commercialUsagePoint, 0, len(seriesByHour))
	for _, point := range seriesByHour {
		series = append(series, *point)
	}
	sort.Slice(series, func(i, j int) bool { return series[i].Timestamp < series[j].Timestamp })

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data": gin.H{
			"start_timestamp": startTime,
			"end_timestamp":   endTime,
			"quota":           remainingQuota,
			"remaining_quota": remainingQuota,
			"used_quota":      usedQuota,
			"balance_usd":     quotaAsUSD(remainingQuota),
			"used_usd":        quotaAsUSD(usedQuota),
			"series":          series,
		},
	})
}
