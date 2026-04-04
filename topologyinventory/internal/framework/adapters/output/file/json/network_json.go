package jsondto

type Network struct {
	Address IP     `json:"address"`
	Name    string `json:"name"`
	CIDR    int    `json:"cidr"`
}
