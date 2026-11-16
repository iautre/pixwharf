package constant

// 驱动迁移模式
const (
	// MIGRATION_MODE_COPY 搬运数据：从源存储读取、写入目标存储，再改写 file 指向。
	MIGRATION_MODE_COPY = "copy"
	// MIGRATION_MODE_SWITCH 只切换指向：不碰对象存储，仅改写 file 的 driver/path，
	// 适用于用户已经用 rclone / ossutil 自行把数据同步到新存储的场景。
	MIGRATION_MODE_SWITCH = "switch"
)

// 迁移任务状态
const (
	MIGRATION_STATUS_PENDING     = "pending"
	MIGRATION_STATUS_RUNNING     = "running"
	MIGRATION_STATUS_SUCCESS     = "success"
	MIGRATION_STATUS_FAILED      = "failed"
	MIGRATION_STATUS_CANCELED    = "canceled"
	MIGRATION_STATUS_INTERRUPTED = "interrupted"
)
