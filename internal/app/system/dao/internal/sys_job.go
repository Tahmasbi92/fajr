// ==========================================================================
// Fajrautomatically generatesdao internaloperation codes。
// Generation Date：2023-01-12 17:43:50
// Generation Path: internal/app/system/dao/internal/sys_job.go
// Generator：fajr
// desc:Scheduled Task
// company:Yunnan Qixun Technology Co., Ltd
// ==========================================================================

package internal

import (
	"context"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SysJobDao is the manager for logic model data accessing and custom defined data operations functions management.
type SysJobDao struct {
	table   string        // Table is the underlying table name of the DAO.
	group   string        // Group is the database configuration group name of current DAO.
	columns SysJobColumns // Columns is the short type for Columns, which contains all the column names of Table for convenient usage.
}

// SysJobColumns defines and stores column names for table sys_job.
type SysJobColumns struct {
	JobId          string //  JobID
	JobName        string // Job name
	JobParams      string // Parameters
	JobGroup       string // Job group name
	InvokeTarget   string // Job method
	CronExpression string // cronexecution expression
	MisfirePolicy  string // Schedule execution policy
	Concurrent     string // Whether to execute concurrently
	Status         string // Status
	CreatedBy      string // Created by
	UpdatedBy      string // Updated by
	Remark         string // Remarks
	CreatedAt      string // Creation time
	UpdatedAt      string // Update time
}

var sysJobColumns = SysJobColumns{
	JobId:          "job_id",
	JobName:        "job_name",
	JobParams:      "job_params",
	JobGroup:       "job_group",
	InvokeTarget:   "invoke_target",
	CronExpression: "cron_expression",
	MisfirePolicy:  "misfire_policy",
	Concurrent:     "concurrent",
	Status:         "status",
	CreatedBy:      "created_by",
	UpdatedBy:      "updated_by",
	Remark:         "remark",
	CreatedAt:      "created_at",
	UpdatedAt:      "updated_at",
}

// NewSysJobDao creates and returns a new DAO object for table data access.
func NewSysJobDao() *SysJobDao {
	return &SysJobDao{
		group:   "default",
		table:   "sys_job",
		columns: sysJobColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *SysJobDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of current dao.
func (dao *SysJobDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *SysJobDao) Columns() SysJobColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *SysJobDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *SysJobDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *SysJobDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
