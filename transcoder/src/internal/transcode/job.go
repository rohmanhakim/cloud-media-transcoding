package transcode

type TranscodeJob struct {
	JobID        string `json:"job_id"`
	InputBucket  string `json:"input_bucket"`
	InputKey     string `json:"input_key"`
	OutputBucket string `json:"output_bucket"`
	OutputKey    string `json:"output_key"`
	Profile      string `json:"profile"`
}
