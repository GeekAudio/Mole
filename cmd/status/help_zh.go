package main

const usageTextZH = `用法：mo status [选项]

查看系统状态。不带参数时打开交互界面，重定向输出时返回一份 JSON 快照。

选项：
  --json                          输出一份 JSON 快照
  --watch                         持续输出换行分隔的 JSON 快照
  --interval DURATION             采集间隔（默认 1s）
  --proc-cpu-alerts               启用持续高 CPU 占用告警（默认开启）
  --proc-cpu-threshold PERCENT    CPU 占用阈值（默认 100）
  --proc-cpu-window DURATION      持续超过阈值的时长（默认 5m）
  -h, --help                      显示此帮助信息

示例：
  mo status                       打开交互界面
  mo status --json                输出一份快照
  mo status --watch --interval 2s 每两秒输出一份快照
`
