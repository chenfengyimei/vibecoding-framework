// Package resources 嵌入可分发框架资源，供 vcf init 物化到项目 .vibecoding/。
package resources

import "embed"

//go:embed core adapters templates schemas toolchains config entrypoints
var FS embed.FS
