package data

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"go-wind-oa/app/core/service/internal/data/ent/workflowlog"
)

func TestLogActionLabel(t *testing.T) {
	assert.Equal(t, "", logActionLabel(nil))

	submit := workflowlog.LogActionSubmit
	approve := workflowlog.LogActionApprove
	reject := workflowlog.LogActionReject
	forward := workflowlog.LogActionForward
	withdraw := workflowlog.LogActionWithdraw
	ret := workflowlog.LogActionReturn

	assert.Equal(t, "已提交", logActionLabel(&submit))
	assert.Equal(t, "已审批通过", logActionLabel(&approve))
	assert.Equal(t, "已审批驳回", logActionLabel(&reject))
	assert.Equal(t, "已转办", logActionLabel(&forward))
	assert.Equal(t, "已撤回", logActionLabel(&withdraw))
	assert.Equal(t, "已退回", logActionLabel(&ret))
}
