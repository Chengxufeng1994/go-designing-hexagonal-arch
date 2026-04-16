package network

type AddNetwork struct {
	NetworkAddress string `json:"networkAddress"`
	NetworkName    string `json:"networkName"`
	NetworkCidr    int    `json:"networkCidr"`
}
