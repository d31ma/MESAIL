type UploadItem struct {
	FileId         string `json:"fileId"`
	UploadPath     string `json:"uploadPath"`
	FileName       string `json:"fileName"`
	MediaType      string `json:"mediaType"`
	Size           int64  `json:"size"`
	Sha256         string `json:"sha256"`
	SizeText       string `json:"sizeText"`
	State          string `json:"state"`
	AttachmentId   string `json:"attachmentId"`
	Problem        string `json:"problem"`
	UploadingLabel string `json:"uploadingLabel"`
	RetryLabel     string `json:"retryLabel"`
	RemoveLabel    string `json:"removeLabel"`
	Place          string `json:"place"`
	ProblemText    string `json:"problemText"`
}
