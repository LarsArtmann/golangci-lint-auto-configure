package constants

import (
	"encoding/json/v2"
	"testing"
)

func TestZZHashDebug(t *testing.T) {
	block := wrapcheckV0110Block()
	canonical, err := json.Marshal(block)
	t.Logf("canonical=%s err=%v", canonical, err)
	t.Logf("hash=%s", HashSettingsBlock(block))
}
