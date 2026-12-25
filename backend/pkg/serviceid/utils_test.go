package serviceid

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestServiceIDHelpers(t *testing.T) {
	assert.Equal(t, ProjectName+"/core", NewDiscoveryName("core"))
	assert.Equal(t, "discovery:///core", MakeDiscoveryAddress("core"))
}
