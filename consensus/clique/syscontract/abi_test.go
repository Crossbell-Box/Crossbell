package syscontract

import (
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/stretchr/testify/require"
)

func TestJsonUnmarshalABI(t *testing.T) {
	for _, abiStr := range []string{DeveloperListInteractiveABI} {
		_, err := abi.JSON(strings.NewReader(DeveloperListInteractiveABI))
		require.NoError(t, err, abiStr)
	}
}
