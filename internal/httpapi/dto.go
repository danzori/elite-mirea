package httpapi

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
