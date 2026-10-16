# ShowDesktopMonitorData

该接口可获取某一计算机在一段时间段(范围：1小时到30天)的数据信息（例如CPU占用率、内存占用率、用户的在线时间段等），最长数据保存时间不能超过180天。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/desktop-monitor/{{desktop_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --desktop_id
    required    string    path    桌面ID。
  --end_time
    required    string    query    监控结束时间：由日期加时间组成，UTC格式，例如“2021-05-11T11:45:42Z”。
  --start_time
    required    string    query    监控开始时间：由日期加时间组成，UTC格式，例如“2021-05-11T11:45:42Z”。
  --metric_name
    optional    string    query    监控查询指标：例如 "cpu_util"，详情见下表；当metric_name为空时，为批量查询| 指标                                  | 指标名称          | 测量对象     | 监控周期 || ------------------------------------- | ----------------- | ------------ | -------- || cpu_util                              | CPU使用率         |    云桌面    | 5分钟    || mem_util                              | 内存使用率        |    云桌面    | 5分钟    || disk_util_inband                      | 磁盘使用率        |    云桌面    | 5分钟    || disk_read_bytes_rate                  | 磁盘读带宽        |    云桌面    | 5分钟    || disk_write_bytes_rate                 | 磁盘写带宽        |    云桌面    | 5分钟    || disk_read_requests_rate               | 磁盘读IOPS        |    云桌面    | 5分钟    || disk_write_requests_rate              | 磁盘写IOPS        |    云桌面    | 5分钟    || network_incoming_bytes_rate_inband    | 带内网络流入速率  |    云桌面    | 5分钟    || network_outgoing_bytes_rate_inband    | 带内网络流出速率  |    云桌面    | 5分钟    || network_incoming_bytes_aggregate_rate | 带外网络流入速率  |    云桌面    | 5分钟    || network_outgoing_bytes_aggregate_rate | 带外网络流出速率  |    云桌面    | 5分钟    || network_vm_connections                | 网络连接数        |    云桌面    | 5分钟    || cpu_credit_usage                      | CPU积分使用量     |    云桌面    | 5分钟    || cpu_credit_balance                    | CPU积分累积量     |    云桌面    | 5分钟    || cpu_surplus_credit_balance            | CPU超额积分累积量 |    云桌面    | 5分钟    || cpu_surplus_credit_charged            | CPU超额积分收费量 |    云桌面    | 5分钟    || user_online_info                      | 用户在线信息      |    云桌面    | -        |
```

## 请求示例

1. 执行 `hcloud Workspace ShowDesktopMonitorData --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ShowDesktopMonitorData --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "desktop_id": "value",
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "metric_name": "value",
    "start_time": "value"
  }
}
```

```bash
hcloud Workspace ShowDesktopMonitorData --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  user_online_info.[N]
    array<string>    桌面监控用户在线状态信息。
  online_status
    integer    计算机登录状态，在线信息没值的情况下，查看计算机登录状态 0 未登录， 1 登录中, 2登录状态同当前。
  cpu_info.[N].average
    number    平均数值。
  cpu_info.[N].timestamp
    integer    时间戳。
  memory_info.[N].average
    number    平均数值。
  memory_info.[N].timestamp
    integer    时间戳。
  disk_util_inband.[N].average
    number    平均数值。
  disk_util_inband.[N].timestamp
    integer    时间戳。
  disk_read_bytes_rate.[N].average
    number    平均数值。
  disk_read_bytes_rate.[N].timestamp
    integer    时间戳。
  disk_write_bytes_rate.[N].average
    number    平均数值。
  disk_write_bytes_rate.[N].timestamp
    integer    时间戳。
  disk_read_requests_rate.[N].average
    number    平均数值。
  disk_read_requests_rate.[N].timestamp
    integer    时间戳。
  disk_write_requests_rate.[N].average
    number    平均数值。
  disk_write_requests_rate.[N].timestamp
    integer    时间戳。
  network_incoming_bytes_rate_inband.[N].average
    number    平均数值。
  network_incoming_bytes_rate_inband.[N].timestamp
    integer    时间戳。
  network_outgoing_bytes_rate_inband.[N].average
    number    平均数值。
  network_outgoing_bytes_rate_inband.[N].timestamp
    integer    时间戳。
  network_incoming_bytes_aggregate_rate.[N].average
    number    平均数值。
  network_incoming_bytes_aggregate_rate.[N].timestamp
    integer    时间戳。
  network_outgoing_bytes_aggregate_rate.[N].average
    number    平均数值。
  network_outgoing_bytes_aggregate_rate.[N].timestamp
    integer    时间戳。
  network_vm_connections.[N].average
    number    平均数值。
  network_vm_connections.[N].timestamp
    integer    时间戳。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cpu_info": [
    {
      "average": 0.4832775919732441,
      "timestamp": 1618810632000
    },
    {
      "average": 0.4832775919732441,
      "timestamp": 1618810931000
    },
    {
      "average": 0.5018382352941176,
      "timestamp": 1618811203000
    },
    {
      "average": 0.4830508474576271,
      "timestamp": 1618812396000
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
