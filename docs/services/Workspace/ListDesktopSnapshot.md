# ListDesktopSnapshot

查询快照列表。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/snapshots`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --create_type
    optional    string    query    快照创建类型。
    - AUTO 定时任务自动创建。
    - MANUALLY 手动创建。
  --desktop_id
    optional    string    query    桌面id。
  --desktop_ids
    optional    array<string>    query    桌面id列表
  --desktop_name
    optional    string    query    桌面名称。
  --desktop_names
    optional    array<string>    query    桌面名称列表
  --disk_type
    optional    string    query    快照类型。
    - SYSTEM_DISK 系统盘。
    - DATA_DISKS 数据盘。
    - ALL 系统盘和数据盘。
  --limit
    optional    integer    query    用于分页查询。默认1000,取值范围1-1000。
  --offset
    optional    integer    query    用于分页查询，查询的起始记录序号，从0开始。
  --snapshot_name
    optional    string    query    快照名称。
  --snapshot_names
    optional    array<string>    query    快照名称列表
  --sort_field
    optional    string    query    排序字段名称，需要结合sort_type字段一起使用。
    - create_time 创建时间。
    - snapshot_name 快照名称。
  --sort_type
    optional    string    query    排序类型，默认升序，需要结合sort_field字段一起使用。
    - ASC 升序。
    - DESC 降序。
  --status
    optional    string    query    快照状态。
    - creating：表示创建中。
    - restoring：表示恢复中。
    - create_success：表示创建成功。
    - create_failed：表示创建快照失败。
    - restore_success：表示快照恢复成功。
    - restore_failed：表示快照恢复失败。
```

## 请求示例

1. 执行 `hcloud Workspace ListDesktopSnapshot --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListDesktopSnapshot --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "create_type": "value",
    "desktop_id": "value",
    "desktop_ids": [
      "value1"
    ],
    "desktop_name": "value",
    "desktop_names": [
      "value1"
    ],
    "disk_type": "value",
    "limit": 1,
    "offset": 1,
    "snapshot_name": "value",
    "snapshot_names": [
      "value1"
    ],
    "sort_field": "value",
    "sort_type": "value",
    "status": "value"
  }
}
```

```bash
hcloud Workspace ListDesktopSnapshot --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  desktop_snapshots.[N].snapshot_id
    string    桌面快照ID。
  desktop_snapshots.[N].snapshot_name
    string    桌面快照记录名称。
  desktop_snapshots.[N].desktop_id
    string    桌面快照对应的桌面id。
  desktop_snapshots.[N].desktop_name
    string    桌面快照对应的桌面名称。
  desktop_snapshots.[N].desktop_sid
    string    桌面快照对应的桌面sid。
  desktop_snapshots.[N].desktop_pool_id
    string    桌面快照对应的桌面池id。
  desktop_snapshots.[N].is_system_disk
    boolean    快照对应磁盘类型，true表示系统盘，false表示数据盘。
  desktop_snapshots.[N].status
    string    快照状态。
    - creating：表示创建中。
    - restoring：表示恢复中。
    - create_success：表示创建成功。
    - create_failed：表示创建快照失败。
    - restore_success：表示快照恢复成功。
    - restore_failed：表示快照恢复失败。
  desktop_snapshots.[N].process
    integer    快照任务进度， 取值范围0-100以及null，null表示该快照无任务，0-100表明该任务进度的百分比。
  desktop_snapshots.[N].description
    string    快照描述。
  desktop_snapshots.[N].create_time
    string    快照的创建时间，UTC时间，格式为：yyyy-MM-dd'T'HH:mm:ss'Z。'
  desktop_snapshots.[N].create_type
    string    快照创建类型。
    - AUTO 定时任务自动创建。
    - MANUALLY 手动创建。
  desktop_snapshots.[N].last_restore_time
    string    快照的最近恢复时间，UTC时间，格式为：yyyy-MM-dd'T'HH:mm:ss'Z。'
  desktop_snapshots.[N].restore_fail_reason
    string    快照恢复失败原因。
  total_count
    integer    桌面快照总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "desktop_snapshots": [
    {
      "create_time": "2024-04-20T08:36:16Z",
      "create_type": "MANUALLY",
      "description": "description。",
      "desktop_id": "7163a7ba-fc09-4238-ab73-0689ea7f54c3",
      "desktop_name": "xzx03",
      "desktop_sid": "22ad6780-3236-4838-b509-8068d254e9de",
      "is_system_disk": true,
      "snapshot_id": "eed156d9-02a5-46f5-8eb1-54f09ab9fbae",
      "snapshot_name": "sys0420_xzx03_1713602176593",
      "status": "create_success"
    },
    {
      "create_time": "2024-04-20T06:50:11Z",
      "create_type": "AUTO",
      "description": "description。",
      "desktop_id": "a3e8d0d0-79df-413d-a327-d702a4fb2e15",
      "desktop_name": "AA",
      "desktop_sid": "1346b13d-d3e4-4965-bfb4-5bb880bf7dbf",
      "is_system_disk": false,
      "snapshot_id": "a7e996da-20db-4de8-8aff-4c8e4c6d5ed3",
      "snapshot_name": "AUTOCREATED_AA_1713595811910",
      "status": "create_success"
    }
  ],
  "total_count": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
