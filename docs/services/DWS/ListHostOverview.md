# ListHostOverview

查询主机概览。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v1.0/{{project_id}}/dms/host-overview`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    required    integer    query    **参数解释**：
    分页单页大小。
    **约束限制**：
    不涉及。
    **取值范围**：
    大于0。
    **默认取值**：
    不限制。
  --offset
    required    integer    query    **参数解释**：
    分页偏移量，从0开始，页数减1。
    **约束限制**：
    不涉及。
    **取值范围**：
    大于等于0。
    **默认取值**：
    0
  --cluster_id
    optional    string    query    **参数解释**：
    集群ID。获取方法请参见[获取集群ID](dws_02_00068.xml)。
    **约束限制**：
    必须是有效的dws集群ID。
    **取值范围**：
    36位UUID。
    **默认取值**：
    不涉及。
  --instance_name
    optional    string    query    **参数解释**：
    实例名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud DWS ListHostOverview --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWS ListHostOverview --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cluster_id": "value",
    "instance_name": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud DWS ListHostOverview --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].instance_name
    string    **参数解释**：
    实例名称。
    **取值范围**：
    不涉及。
  [N].host_name
    string    **参数解释**：
    主机名称。
    **取值范围**：
    不涉及。
  [N].host_stat
    string    **参数解释**：
    主机状态。
    **取值范围**：
    不涉及。
  [N].work_ip
    string    **参数解释**：
    IP地址。
    **取值范围**：
    不涉及。
  [N].mem_free
    number    **参数解释**：
    系统中未使用的内存(GB)。
    **取值范围**：
    不涉及。
  [N].mem_total
    number    **参数解释**：
    总内存(GB)。
    **取值范围**：
    不涉及。
  [N].mem_usage
    number    **参数解释**：
    内存使用率(GB)。
    **取值范围**：
    不涉及。
  [N].mem_cached
    number    **参数解释**：
    缓存内存(GB)。
    **取值范围**：
    不涉及。
  [N].mem_buffer
    number    **参数解释**：
    缓冲内存(MB)。
    **取值范围**：
    不涉及。
  [N].swap_free
    number    **参数解释**：
    ram暂存在swap中的大小(GB)。
    **取值范围**：
    不涉及。
  [N].swap_total
    number    **参数解释**：
    交换空间总和(GB)。
    **取值范围**：
    不涉及。
  [N].cpu_usage
    number    **参数解释**：
    CPU使用率(%)。
    **取值范围**：
    不涉及。
  [N].cpu_usage_sys
    number    **参数解释**：
    系统CPU占用率(%)。
    **取值范围**：
    不涉及。
  [N].cpu_usage_usr
    number    **参数解释**：
    用户CPU占用率(%)。
    **取值范围**：
    不涉及。
  [N].cpu_idle
    number    **参数解释**：
    空闲CPU占用率(%)。
    **取值范围**：
    不涉及。
  [N].cpu_iowait
    number    **参数解释**：
    IO等待(%)。
    **取值范围**：
    不涉及。
  [N].disk_usage_avg
    number    **参数解释**：
    磁盘平均使用率(%)。
    **取值范围**：
    不涉及。
  [N].disk_total
    number    **参数解释**：
    磁盘总容量(GB)。
    **取值范围**：
    不涉及。
  [N].disk_used
    number    **参数解释**：
    磁盘使用容量(GB)。
    **取值范围**：
    不涉及。
  [N].disk_available
    number    **参数解释**：
    磁盘可用容量(GB)。
    **取值范围**：
    不涉及。
  [N].disk_io
    number    **参数解释**：
    磁盘IO(KB/s)。
    **取值范围**：
    不涉及。
  [N].disk_io_read
    number    **参数解释**：
    磁盘读速率(KB/s)。
    **取值范围**：
    不涉及。
  [N].disk_io_write
    number    **参数解释**：
    磁盘写速率(KB/s)。
    **取值范围**：
    不涉及。
  [N].tcp_resend_rate
    number    **参数解释**：
    TCP协议栈重传率(%)。
    **取值范围**：
    不涉及。
  [N].net_io
    number    **参数解释**：
    网络IO(KB/s)。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "cpu_idle": 90.57,
    "cpu_iowait": 0.12,
    "cpu_usage": 8.93,
    "cpu_usage_sys": 3.37,
    "cpu_usage_usr": 5.56,
    "disk_available": 522,
    "disk_io": 19.75,
    "disk_io_read": 0,
    "disk_io_write": 19.75,
    "disk_total": 548.76,
    "disk_usage_avg": 4.44,
    "disk_used": 24.38,
    "host_name": "host-172-16-11-62",
    "host_stat": "ONLINE",
    "instance_name": "dms-test07-dws-cn-cn-1-1",
    "mem_buffer": 249.34,
    "mem_cached": 9.26,
    "mem_free": 1.45,
    "mem_total": 14.89,
    "mem_usage": 26.4,
    "net_io": 0,
    "swap_free": 0,
    "swap_total": 0,
    "tcp_resend_rate": 0,
    "work_ip": "172.16.106.168"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
