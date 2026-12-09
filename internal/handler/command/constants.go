package command

import "regexp"

// itemRef 匹配同时带仓库名和编号的命令参数。
var itemRef = regexp.MustCompile(`^([A-Za-z0-9-]+/[A-Za-z0-9_.-]+)[#/\s]+([0-9]+)$`)
