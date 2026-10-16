# ShowDataSyncTask

查询单个数据同步任务

- 云服务：MAS（MAS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/namespaces/{{namespace_id}}/data-sync/{{id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    path    id
  --namespace_id
    required    string    path    -
```

## 请求示例

```bash
hcloud MAS ShowDataSyncTask --cli-profile=profileName --project_id=value --id=value --namespace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  created_date
    string    -
  data_guard_minitor.[N].bandwidth
    string    -
  data_guard_minitor.[N].child_job_id
    string    -
  data_guard_minitor.[N].cpuUsed_percent
    string    -
  data_guard_minitor.[N].dst_delay
    integer    -
  data_guard_minitor.[N].dst_io
    string    -
  data_guard_minitor.[N].dst_normal
    boolean    -
  data_guard_minitor.[N].dst_offset
    string    -
  data_guard_minitor.[N].dst_rps
    string    -
  data_guard_minitor.[N].job_direction
    string    -
  data_guard_minitor.[N].mem_used_inMB
    string    -
  data_guard_minitor.[N].node_mem_inMB
    integer    -
  data_guard_minitor.[N].node_offset
    string    -
  data_guard_minitor.[N].node_volume_inGB
    integer    -
  data_guard_minitor.[N].sr_delay
    integer    -
  data_guard_minitor.[N].sr_offset
    string    -
  data_guard_minitor.[N].src_io
    string    -
  data_guard_minitor.[N].src_normal
    boolean    -
  data_guard_minitor.[N].src_rps
    string    -
  data_guard_minitor.[N].trans_inMB
    string    -
  data_guard_minitor.[N].trans_lines
    string    -
  data_guard_minitor.[N].volume_used_inGB
    string    -
  deletedDate
    string    -
  description
    string    -
  detail
    string    -
  id
    string    -
  job_id
    string    -
  job_status
    string    -
  name
    string    -
  namespace_id
    string    -
  source_datasource.created_date
    string    -
  source_datasource.deletedDate
    string    -
  source_datasource.description
    string    -
  source_datasource.id
    string    -
  source_datasource.multi_active_zone.available_zone.[N]
    array<string>    -
  source_datasource.multi_active_zone.created_date
    string    -
  source_datasource.multi_active_zone.description
    string    -
  source_datasource.multi_active_zone.id
    string    -
  source_datasource.multi_active_zone.is_master
    boolean    -
  source_datasource.multi_active_zone.name
    string    -
  source_datasource.multi_active_zone.namespace_id
    string    -
  source_datasource.multi_active_zone.region
    string    -
  source_datasource.multi_active_zone.region_name
    string    -
  source_datasource.multi_active_zone.spec
    object    -
  source_datasource.multi_active_zone.type
    integer    -
  source_datasource.multi_active_zone.updated_date
    string    -
  source_datasource.multi_active_zone_id
    string    -
  source_datasource.name
    string    -
  source_datasource.namespace_id
    string    -
  source_datasource.spec.db_name
    string    -
  source_datasource.spec.instance_id
    string    -
  source_datasource.spec.instance_name
    string    -
  source_datasource.spec.instance_type
    string    -
  source_datasource.spec.servers.[N].host
    string    -
  source_datasource.spec.servers.[N].port
    integer    -
  source_datasource.spec.username
    string    -
  source_datasource.type
    string    -
  source_datasource.updated_date
    string    -
  source_id
    string    -
  spec.child_ids.[N]
    array<string>    -
  spec.data_sync_task_spec.drs_config.alarm_notify.delay_time
    integer    -
  spec.data_sync_task_spec.drs_config.alarm_notify.is_set_task_exception_notify
    boolean    -
  spec.data_sync_task_spec.drs_config.alarm_notify.rpo_delay
    integer    -
  spec.data_sync_task_spec.drs_config.alarm_notify.rto_delay
    integer    -
  spec.data_sync_task_spec.drs_config.alarm_notify.topic_urn
    string    -
  spec.data_sync_task_spec.drs_config.expired_days
    string    -
  spec.data_sync_task_spec.drs_config.speed_limit.begin_period
    string    -
  spec.data_sync_task_spec.drs_config.speed_limit.end_period
    string    -
  spec.data_sync_task_spec.drs_config.speed_limit.is_speed_limit
    boolean    -
  spec.data_sync_task_spec.drs_config.speed_limit.speed_limit
    integer    -
  spec.job_create_time
    string    -
  spec.job_id
    string    -
  spec.job_name
    string    -
  spec.job_status
    string    -
  status
    string    -
  sync_architecture
    integer    -
  sync_tool
    integer    -
  target_datasource.created_date
    string    -
  target_datasource.deletedDate
    string    -
  target_datasource.description
    string    -
  target_datasource.id
    string    -
  target_datasource.multi_active_zone.available_zone.[N]
    array<string>    -
  target_datasource.multi_active_zone.created_date
    string    -
  target_datasource.multi_active_zone.description
    string    -
  target_datasource.multi_active_zone.id
    string    -
  target_datasource.multi_active_zone.is_master
    boolean    -
  target_datasource.multi_active_zone.name
    string    -
  target_datasource.multi_active_zone.namespace_id
    string    -
  target_datasource.multi_active_zone.region
    string    -
  target_datasource.multi_active_zone.region_name
    string    -
  target_datasource.multi_active_zone.spec
    object    -
  target_datasource.multi_active_zone.type
    integer    -
  target_datasource.multi_active_zone.updated_date
    string    -
  target_datasource.multi_active_zone_id
    string    -
  target_datasource.name
    string    -
  target_datasource.namespace_id
    string    -
  target_datasource.spec.db_name
    string    -
  target_datasource.spec.instance_id
    string    -
  target_datasource.spec.instance_name
    string    -
  target_datasource.spec.instance_type
    string    -
  target_datasource.spec.servers.[N].host
    string    -
  target_datasource.spec.servers.[N].port
    integer    -
  target_datasource.spec.username
    string    -
  target_datasource.type
    string    -
  target_datasource.updated_date
    string    -
  target_id
    string    -
  updated_date
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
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
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
