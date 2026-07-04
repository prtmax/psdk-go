package variable

import (
	"fmt"
	"testing"
)

func TestReplaceVariable(t *testing.T) {
	var text = `TEXT {{ ABC   }} fet {{ ABC}}   {{DEF}}{{GHJ}} \{{JKL}}{{XYZ}}`
	var variable = make(map[string]string)
	variable["ABC"] = "Some"
	variable["DEF"] = "Thing"
	ret := ReplaceVariable(text, variable)
	fmt.Println(ret)
}
