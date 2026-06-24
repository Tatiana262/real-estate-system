package taskprogresspublisher

type ProgressDTO struct {
	TaskID  string `json:"task_id"`
	New     int    `json:"new"`
	Updated int    `json:"updated"`
	Pinged  int    `json:"pinged"`
	Errors  int    `json:"errors"`
}
