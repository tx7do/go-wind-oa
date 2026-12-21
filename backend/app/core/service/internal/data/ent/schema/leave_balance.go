package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/tx7do/go-crud/entgo/mixin"
)

// LeaveBalance holds the schema definition for the LeaveBalance entity.
type LeaveBalance struct {
	ent.Schema
}

func (LeaveBalance) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{
			Table:     "oa_leave_balance",
			Charset:   "utf8mb4",
			Collation: "utf8mb4_bin",
		},
		entsql.WithComments(true),
		schema.Comment("OA 假期额度表（用户 x 类型 x 年度）"),
	}
}

// Fields of the LeaveBalance.
func (LeaveBalance) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("user_id").
			Comment("用户ID"),

		field.Int64("leave_type_id").
			Comment("请假类型ID"),

		field.Int("year").
			Comment("年度"),

		field.Float("total_days").
			Comment("总额度（天）").
			Default(0),

		field.Float("used_days").
			Comment("已用（天）").
			Default(0),

		// 结转幂等戳：该年度余额已结转至次年的时间，非空即跳过（同
		// workflow_task reminded_at/escalated_at 的「只执行一次」模式）。
		field.Time("carried_at").
			Comment("结转执行时间（幂等戳，空=未结转）").
			Optional().
			Nillable(),
	}
}

// Mixin of the LeaveBalance.
func (LeaveBalance) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.AutoIncrementId64{},
		mixin.TimeAt{},
		mixin.OperatorID64{},
		mixin.TenantID[int64]{},
	}
}

func (LeaveBalance) Indexes() []ent.Index {
	return []ent.Index{
		// 租户筛选
		index.Fields("tenant_id").
			StorageKey("idx_oa_leave_balance_tenant"),

		// 租户 + 用户（查本人额度）
		index.Fields("tenant_id", "user_id").
			StorageKey("idx_oa_leave_balance_tenant_user"),

		// 租户 + 用户 + 类型 + 年度 唯一
		index.Fields("tenant_id", "user_id", "leave_type_id", "year").
			Unique().
			StorageKey("uix_oa_leave_balance_tenant_user_type_year"),
	}
}
