package jsondto

type IP struct {
	Address  string   `json:"address"`
	Protocol Protocol `json:"protocol"`
}
