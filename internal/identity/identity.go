package identity

// Single source of truth for CLI naming and portable storage identifiers.
// When cloning eucli-cli-base for a new CLI, update these constants first.
const (
	BinName          = "eucli-cli"
	Summary          = "独立单体命令行参考模板（零业务白板）"
	DataDirSubfolder = "eucli-cli-data"
	DataDirEnvVar    = "EUCLI_CLI_DATA_DIR"
	LockFileName     = ".eucli-cli.lock"
	ConfigFileName   = "config.json"
)
