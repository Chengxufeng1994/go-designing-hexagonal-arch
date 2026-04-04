package jsondto

type Router struct {
	RouterID      string     `json:"routerId"`
	RouterType    RouterType `json:"routerType"`
	NetworkSwitch Switch     `json:"networkSwitch"`
}
