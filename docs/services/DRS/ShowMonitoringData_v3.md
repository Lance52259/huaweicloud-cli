# ShowMonitoringData

根据任务ID查询容灾监控数据。

- 云服务：DRS（DRS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/jobs/disaster-recovery-monitoring-data`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型
  --jobs.[N]
    required    array<string>    body    查询任务请求体
```

## 请求示例

1. 执行 `hcloud DRS ShowMonitoringData/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS ShowMonitoringData/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "jobs": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DRS ShowMonitoringData/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  results.[N].id
    string    任务id
  results.[N].data_guard_minitor.bandwidth
    string    带宽。
  results.[N].data_guard_minitor.cpuUsed_percent
    string    cpu百分比。
  results.[N].data_guard_minitor.dst_delay
    integer    目标库时延。
  results.[N].data_guard_minitor.dst_io
    string    目标io。
  results.[N].data_guard_minitor.dst_normal
    boolean    目标库连接状态。
  results.[N].data_guard_minitor.dst_offset
    string    目标库offSet位点。
  results.[N].data_guard_minitor.dst_rps
    string    目标rps。
  results.[N].data_guard_minitor.mem_used_inMB
    string    内存使用。
  results.[N].data_guard_minitor.node_mem_inMB
    integer    node内存总大小。
  results.[N].data_guard_minitor.node_offset
    string    迁移实例offSet位点。
  results.[N].data_guard_minitor.node_volume_inGB
    integer    node磁盘总大小。
  results.[N].data_guard_minitor.sr_delay
    integer    源库时延。
  results.[N].data_guard_minitor.sr_offset
    string    源库offSet位点。
  results.[N].data_guard_minitor.src_io
    string    源io。
  results.[N].data_guard_minitor.src_normal
    boolean    源库连接状态。
  results.[N].data_guard_minitor.src_rps
    string    源rps。
  results.[N].data_guard_minitor.trans_inMB
    string    迁移数据量。
  results.[N].data_guard_minitor.trans_lines
    string    迁移数据行数。
  results.[N].data_guard_minitor.volume_used_inGB
    string    磁盘使用。
  results.[N].data_guard_minitor.migration_bytes_per_second
    integer    每秒迁移字节大小。
  count
    integer    查询总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "results": [
    {
      "data_guard_minitor": {
        "bandwidth": "37",
        "cpuUsed_percent": "1.4",
        "dst_delay": 81046806,
        "dst_io": "0.0",
        "dst_normal": true,
        "dst_offset": "N/A",
        "dst_rps": "0",
        "mem_used_inMB": "2166",
        "migration_bytes_per_second": 789456,
        "node_mem_inMB": 8192,
        "node_offset": "mysql-bin.000445:191",
        "node_volume_inGB": 100,
        "sr_delay": 0,
        "sr_offset": "mysql-bin.000445:191",
        "src_io": "0.0",
        "src_normal": true,
        "src_rps": "0",
        "trans_inMB": "0",
        "trans_lines": "0",
        "volume_used_inGB": "5"
      },
      "id": "b683ea69-a29c-456f-952f-2b682180jb52"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
