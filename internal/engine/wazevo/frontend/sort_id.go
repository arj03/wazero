package frontend

import (
	"sort"

	"github.com/tetratelabs/wazero/internal/engine/wazevo/ssa"
)

func sortSSAValueIDs(IDs []ssa.ValueID) {
	sort.Slice(IDs, func(i, j int) bool { return IDs[i] < IDs[j] })
}
