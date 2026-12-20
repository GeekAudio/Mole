//go:build darwin

package main

const usageTextZH = `用法：mo analyze [选项] [路径…]

查看磁盘占用。不指定路径时，显示整台 Mac 的概览。

选项：
  --json          以 JSON 输出分析结果，多个路径使用 JSONL
  -h, --help      显示此帮助信息

示例：
  mo analyze                   查看整台 Mac 的概览
  mo analyze ~/Library         扫描指定目录
  mo analyze --json /Volumes   输出单个目录的 JSON
  mo analyze --json ~/A ~/B     输出多个目录的 JSONL
`
