package package1

import (
	"fmt"
	"learn/package/package2"
)

func init() {
	fmt.Println("package1初始化")
}

var Value = "package1"

func main() {
	_ = package2.Value
}
