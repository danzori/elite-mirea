package main

import "time"

type Project struct {
	ID        int64     `gorm:"primaryKey" json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

type Task struct {
	ID        int64     `gorm:"primaryKey"                         json:"id"`
	ProjectID int64     `json:"project_id"`
	Project   Project   `gorm:"foreignKey:ProjectID;references:ID" json:"project"`
	Title     string    `json:"title"`
	Status    string    `json:"status"`
	Priority  int16     `json:"priority"`
	CreatedAt time.Time `json:"created_at"`
}

type createRequest struct {
	ProjectID int64  `binding:"required,gt=0"        json:"project_id"`
	Title     string `binding:"required"             json:"title"`
	Priority  int16  `binding:"required,min=1,max=3" json:"priority"`
}

type updateRequest struct {
	Title    string `binding:"required"                json:"title"`
	Status   string `binding:"required,oneof=new done" json:"status"`
	Priority int16  `binding:"required,min=1,max=3"    json:"priority"`
}
