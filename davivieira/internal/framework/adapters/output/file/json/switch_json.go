package jsondto

type Switch struct {
	SwitchID   string     `json:"switchId"`
	SwitchType SwitchType `json:"switchType"`
	Networks   []Network  `json:"networks"`
	Address    IP         `json:"address"`
}
