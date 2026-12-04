package desktop

import (
	"context"

	"github.com/wt68/runcode/internal/vaulttool"
	"gitlab.ouc-online.com.cn/aibase/agentloop/permissions"
)

// vaultToolApprover 让保险箱工具直接进入各自的专用确认弹窗。
// 专用弹窗是唯一用户确认；工具自身拒绝、取消或超时都会失败关闭。
type vaultToolApprover struct {
	inner permissions.Approver
}

func (v vaultToolApprover) Prompt(ctx context.Context, req permissions.ApprovalRequest) (permissions.ApprovalResponse, error) {
	switch req.Summary.ToolName {
	case vaulttool.Name, vaulttool.UseEnv:
		return permissions.ApprovalResponse{
			Effect: permissions.EffectAllow,
			Scope:  permissions.ApprovalScopeOnce,
		}, nil
	default:
		return v.inner.Prompt(ctx, req)
	}
}
