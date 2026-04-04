package valueobject

import "fmt"

type Activity struct {
	srcHost string
	dstHost string
}

func NewActivity(srcHost, dstHost string) Activity {
	return Activity{
		srcHost: srcHost,
		dstHost: dstHost,
	}
}

func (a Activity) SrcHost() string {
	return a.srcHost
}

func (a Activity) DstHost() string {
	return a.dstHost
}

func (a Activity) String() string {
	return fmt.Sprintf(
		"Activity {\n  srcHost = %s\n  dstHost = %s\n}",
		a.srcHost,
		a.dstHost,
	)
}
