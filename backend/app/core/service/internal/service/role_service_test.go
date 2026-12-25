package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
)

func TestHasMaskPath(t *testing.T) {
	// nil mask 视为全字段写入
	assert.True(t, hasMaskPath(nil, "parent_id", "parentId"))

	mask := &fieldmaskpb.FieldMask{Paths: []string{"name", "parentId"}}
	assert.True(t, hasMaskPath(mask, "parent_id", "parentId"))
	assert.False(t, hasMaskPath(mask, "permissions"))
	assert.False(t, hasMaskPath(&fieldmaskpb.FieldMask{Paths: []string{}}, "name"))
}
