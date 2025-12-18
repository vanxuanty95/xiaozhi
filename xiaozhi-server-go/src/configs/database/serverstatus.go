package database

import (
	"math"
	"strconv"
	"time"
	"xiaozhi-server-go/src/models"
)

func GetServerStatus() (*models.ServerStatus, error) {
	var status models.ServerStatus
	// Use fixed ID (models.ServerStatusID), create if not exists, ensure only one record is saved
	if err := GetDB().FirstOrCreate(&status, models.ServerStatus{ID: ServerStatusID}).Error; err != nil {
		return nil, err
	}
	return &status, nil
}

// Use ServerStatusID, only save one record
func UpdateServerStatus(CPUUsage float64, memoryUsage float64, onlineDeviceNum int, onlineSessionNum int) error {
	// Keep two decimal places
	CPUUsageStr := strconv.FormatFloat(math.Round(CPUUsage*100)/100, 'f', 2, 64)
	memoryUsageStr := strconv.FormatFloat(math.Round(memoryUsage*100)/100, 'f', 2, 64)

	status := models.ServerStatus{
		ID:               ServerStatusID,
		CPUUsage:         CPUUsageStr,
		MemoryUsage:      memoryUsageStr,
		OnlineDeviceNum:  onlineDeviceNum,
		OnlineSessionNum: onlineSessionNum,
		UpdatedAt:        time.Now(),
	}

	// Update or insert the same record based on fixed ID
	return GetDB().Save(&status).Error
}
