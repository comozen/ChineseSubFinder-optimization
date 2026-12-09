package backend

type ReplyJobThings struct {
	JobID     string `json:"job_id"`
	JobStatus int    `json:"job_status"`
	Message   string `json:"message"`
}
