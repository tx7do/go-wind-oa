package task

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCreateBackupTaskID(t *testing.T) {
	assert.Equal(t, "backup:42", CreateBackupTaskID(42))
	assert.Equal(t, "backup:0", CreateBackupTaskID(0))
}
