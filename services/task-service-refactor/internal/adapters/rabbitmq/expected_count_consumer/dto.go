package expectedcountconsumer

type ExpectedCountDTO struct {
	TaskID string `json:"task_id"`
	Total  int    `json:"expected_items"`
}
