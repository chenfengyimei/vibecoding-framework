package git

import "os"

// osEnviron 间接调用 os.Environ，便于测试隔离。
func osEnviron() []string { return os.Environ() }
