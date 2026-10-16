# SwitchoverDataSyncTask

批量主备倒换

- 云服务：MAS（MAS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/namespaces/{{namespace_id}}/data-sync/batch-switchover`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --namespace_id
    required    string    path    -
  --[N]
    optional    array<string>    body    -
```

## 请求示例

1. 执行 `hcloud MAS SwitchoverDataSyncTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MAS SwitchoverDataSyncTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "namespace_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud MAS SwitchoverDataSyncTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].created_date
    string    -
  [N].data_guard_minitor.[N].bandwidth
    string    -
  [N].data_guard_minitor.[N].child_job_id
    string    -
  [N].data_guard_minitor.[N].cpuUsed_percent
    string    -
  [N].data_guard_minitor.[N].dst_delay
    integer    -
  [N].data_guard_minitor.[N].dst_io
    string    -
  [N].data_guard_minitor.[N].dst_normal
    boolean    -
  [N].data_guard_minitor.[N].dst_offset
    string    -
  [N].data_guard_minitor.[N].dst_rps
    string    -
  [N].data_guard_minitor.[N].job_direction
    string    -
  [N].data_guard_minitor.[N].mem_used_inMB
    string    -
  [N].data_guard_minitor.[N].node_mem_inMB
    integer    -
  [N].data_guard_minitor.[N].node_offset
    string    -
  [N].data_guard_minitor.[N].node_volume_inGB
    integer    -
  [N].data_guard_minitor.[N].sr_delay
    integer    -
  [N].data_guard_minitor.[N].sr_offset
    string    -
  [N].data_guard_minitor.[N].src_io
    string    -
  [N].data_guard_minitor.[N].src_normal
    boolean    -
  [N].data_guard_minitor.[N].src_rps
    string    -
  [N].data_guard_minitor.[N].trans_inMB
    string    -
  [N].data_guard_minitor.[N].trans_lines
    string    -
  [N].data_guard_minitor.[N].volume_used_inGB
    string    -
  [N].deletedDate
    string    -
  [N].description
    string    -
  [N].detail
    string    -
  [N].id
    string    -
  [N].job_id
    string    -
  [N].job_status
    string    -
  [N].name
    string    -
  [N].namespace_id
    string    -
  [N].source_datasource.created_date
    string    -
  [N].source_datasource.deletedDate
    string    -
  [N].source_datasource.description
    string    -
  [N].source_datasource.id
    string    -
  [N].source_datasource.multi_active_zone.available_zone.[N]
    array<string>    -
  [N].source_datasource.multi_active_zone.created_date
    string    -
  [N].source_datasource.multi_active_zone.description
    string    -
  [N].source_datasource.multi_active_zone.id
    string    -
  [N].source_datasource.multi_active_zone.is_master
    boolean    -
  [N].source_datasource.multi_active_zone.name
    string    -
  [N].source_datasource.multi_active_zone.namespace_id
    string    -
  [N].source_datasource.multi_active_zone.region
    string    -
  [N].source_datasource.multi_active_zone.region_name
    string    -
  [N].source_datasource.multi_active_zone.spec
    object    -
  [N].source_datasource.multi_active_zone.type
    integer    -
  [N].source_datasource.multi_active_zone.updated_date
    string    -
  [N].source_datasource.multi_active_zone_id
    string    -
  [N].source_datasource.name
    string    -
  [N].source_datasource.namespace_id
    string    -
  [N].source_datasource.spec.db_name
    string    -
  [N].source_datasource.spec.instance_id
    string    -
  [N].source_datasource.spec.instance_name
    string    -
  [N].source_datasource.spec.instance_type
    string    -
  [N].source_datasource.spec.servers.[N].host
    string    -
  [N].source_datasource.spec.servers.[N].port
    integer    -
  [N].source_datasource.spec.username
    string    -
  [N].source_datasource.type
    string    -
  [N].source_datasource.updated_date
    string    -
  [N].source_id
    string    -
  [N].spec.child_ids.[N]
    array<string>    -
  [N].spec.data_sync_task_spec.drs_config.alarm_notify.delay_time
    integer    -
  [N].spec.data_sync_task_spec.drs_config.alarm_notify.is_set_task_exception_notify
    boolean    -
  [N].spec.data_sync_task_spec.drs_config.alarm_notify.rpo_delay
    integer    -
  [N].spec.data_sync_task_spec.drs_config.alarm_notify.rto_delay
    integer    -
  [N].spec.data_sync_task_spec.drs_config.alarm_notify.topic_urn
    string    -
  [N].spec.data_sync_task_spec.drs_config.expired_days
    string    -
  [N].spec.data_sync_task_spec.drs_config.speed_limit.begin_period
    string    -
  [N].spec.data_sync_task_spec.drs_config.speed_limit.end_period
    string    -
  [N].spec.data_sync_task_spec.drs_config.speed_limit.is_speed_limit
    boolean    -
  [N].spec.data_sync_task_spec.drs_config.speed_limit.speed_limit
    integer    -
  [N].spec.job_create_time
    string    -
  [N].spec.job_id
    string    -
  [N].spec.job_name
    string    -
  [N].spec.job_status
    string    -
  [N].status
    string    -
  [N].sync_architecture
    integer    -
  [N].sync_tool
    integer    -
  [N].target_datasource.created_date
    string    -
  [N].target_datasource.deletedDate
    string    -
  [N].target_datasource.description
    string    -
  [N].target_datasource.id
    string    -
  [N].target_datasource.multi_active_zone.available_zone.[N]
    array<string>    -
  [N].target_datasource.multi_active_zone.created_date
    string    -
  [N].target_datasource.multi_active_zone.description
    string    -
  [N].target_datasource.multi_active_zone.id
    string    -
  [N].target_datasource.multi_active_zone.is_master
    boolean    -
  [N].target_datasource.multi_active_zone.name
    string    -
  [N].target_datasource.multi_active_zone.namespace_id
    string    -
  [N].target_datasource.multi_active_zone.region
    string    -
  [N].target_datasource.multi_active_zone.region_name
    string    -
  [N].target_datasource.multi_active_zone.spec
    object    -
  [N].target_datasource.multi_active_zone.type
    integer    -
  [N].target_datasource.multi_active_zone.updated_date
    string    -
  [N].target_datasource.multi_active_zone_id
    string    -
  [N].target_datasource.name
    string    -
  [N].target_datasource.namespace_id
    string    -
  [N].target_datasource.spec.db_name
    string    -
  [N].target_datasource.spec.instance_id
    string    -
  [N].target_datasource.spec.instance_name
    string    -
  [N].target_datasource.spec.instance_type
    string    -
  [N].target_datasource.spec.servers.[N].host
    string    -
  [N].target_datasource.spec.servers.[N].port
    integer    -
  [N].target_datasource.spec.username
    string    -
  [N].target_datasource.type
    string    -
  [N].target_datasource.updated_date
    string    -
  [N].target_id
    string    -
  [N].updated_date
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "created_date": "string",
    "data_guard_minitor": [
      {
        "bandwidth": "string",
        "child_job_id": "string",
        "cpuUsed_percent": "string",
        "dst_delay": 0,
        "dst_io": "string",
        "dst_normal": true,
        "dst_offset": "string",
        "dst_rps": "string",
        "job_direction": "string",
        "mem_used_inMB": "string",
        "node_mem_inMB": 0,
        "node_offset": "string",
        "node_volume_inGB": 0,
        "sr_delay": 0,
        "sr_offset": "string",
        "src_io": "string",
        "src_normal": true,
        "src_rps": "string",
        "trans_inMB": "string",
        "trans_lines": "string",
        "volume_used_inGB": "string"
      }
    ],
    "deletedDate": "string",
    "description": "string",
    "detail": "string",
    "id": "string",
    "job_id": "string",
    "job_status": "string",
    "name": "string",
    "namespace_id": "string",
    "source_datasource": {
      "created_date": "string",
      "deletedDate": "string",
      "description": "string",
      "id": "string",
      "multi_active_zone": {
        "available_zone": [
          "string"
        ],
        "created_date": "string",
        "description": "string",
        "id": "string",
        "is_master": true,
        "name": "string",
        "namespace_id": "string",
        "region": "string",
        "region_name": "string",
        "spec": {},
        "type": 0,
        "updated_date": "string"
      },
      "multi_active_zone_id": "string",
      "name": "string",
      "namespace_id": "string",
      "spec": {
        "db_name": "string",
        "instance_id": "string",
        "instance_name": "string",
        "instance_type": "string",
        "servers": [
          {
            "host": "string",
            "port": 0
          }
        ],
        "username": "string"
      },
      "type": "string",
      "updated_date": "string"
    },
    "source_id": "string",
    "spec": {
      "child_ids": [
        "string"
      ],
      "data_sync_task_spec": {
        "drs_config": {
          "alarm_notify": {
            "delay_time": 0,
            "is_set_task_exception_notify": true,
            "rpo_delay": 0,
            "rto_delay": 0,
            "topic_urn": "string"
          },
          "expired_days": "string",
          "speed_limit": {
            "begin_period": "string",
            "end_period": "string",
            "is_speed_limit": true,
            "speed_limit": 0
          }
        }
      },
      "job_create_time": "string",
      "job_id": "string",
      "job_name": "string",
      "job_status": "string"
    },
    "status": "string",
    "sync_architecture": 0,
    "sync_tool": 0,
    "target_datasource": {
      "created_date": "string",
      "deletedDate": "string",
      "description": "string",
      "id": "string",
      "multi_active_zone": {
        "available_zone": [
          "string"
        ],
        "created_date": "string",
        "description": "string",
        "id": "string",
        "is_master": true,
        "name": "string",
        "namespace_id": "string",
        "region": "string",
        "region_name": "string",
        "spec": {},
        "type": 0,
        "updated_date": "string"
      },
      "multi_active_zone_id": "string",
      "name": "string",
      "namespace_id": "string",
      "spec": {
        "db_name": "string",
        "instance_id": "string",
        "instance_name": "string",
        "instance_type": "string",
        "servers": [
          {
            "host": "string",
            "port": 0
          }
        ],
        "username": "string"
      },
      "type": "string",
      "updated_date": "string"
    },
    "target_id": "string",
    "updated_date": "string"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
