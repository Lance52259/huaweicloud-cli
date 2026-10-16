# CreateDataSyncTask

创建数据同步任务

- 云服务：MAS（MAS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/namespaces/{{namespace_id}}/data-sync`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --namespace_id
    required    string    path    -
  --[N].description
    optional    string    body    -
  --[N].id
    optional    string    body    -
  --[N].name
    optional    string    body    -
  --[N].namespace_id
    optional    string    body    -
  --[N].source
    optional    string    body    -
  --[N].spec.drs_config.alarm_notify.delay_time
    optional    integer    body    -
  --[N].spec.drs_config.alarm_notify.is_set_task_exception_notify
    optional    boolean    body    -
  --[N].spec.drs_config.alarm_notify.rpo_delay
    optional    integer    body    -
  --[N].spec.drs_config.alarm_notify.rto_delay
    optional    integer    body    -
  --[N].spec.drs_config.alarm_notify.topic_urn
    optional    string    body    -
  --[N].spec.drs_config.expired_days
    optional    string    body    -
  --[N].spec.drs_config.speed_limit.begin_period
    optional    string    body    -
  --[N].spec.drs_config.speed_limit.end_period
    optional    string    body    -
  --[N].spec.drs_config.speed_limit.is_speed_limit
    optional    boolean    body    -
  --[N].spec.drs_config.speed_limit.speed_limit
    optional    integer    body    -
  --[N].sync_architecture
    optional    integer    body    -
  --[N].sync_tool
    optional    integer    body    -
  --[N].target
    optional    string    body    -
```

## 请求示例

1. 执行 `hcloud MAS CreateDataSyncTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MAS CreateDataSyncTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "id": "value",
    "name": "value",
    "namespace_id": "value",
    "source": "value",
    "spec": {
      "drs_config": {
        "alarm_notify": {
          "delay_time": 1,
          "is_set_task_exception_notify": true,
          "rpo_delay": 1,
          "rto_delay": 1,
          "topic_urn": "value"
        },
        "expired_days": "value",
        "speed_limit": {
          "begin_period": "value",
          "end_period": "value",
          "is_speed_limit": true,
          "speed_limit": 1
        }
      }
    },
    "sync_architecture": 1,
    "sync_tool": 1,
    "target": "value"
  },
  "path": {
    "namespace_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud MAS CreateDataSyncTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].created_date
    string    -
  [N].datasourceSource.created_date
    string    -
  [N].datasourceSource.deletedDate
    string    -
  [N].datasourceSource.description
    string    -
  [N].datasourceSource.id
    string    -
  [N].datasourceSource.key_hash
    string    -
  [N].datasourceSource.multiActiveZone.availableZone.[N]
    array<string>    -
  [N].datasourceSource.multiActiveZone.created_date
    string    -
  [N].datasourceSource.multiActiveZone.description
    string    -
  [N].datasourceSource.multiActiveZone.id
    string    -
  [N].datasourceSource.multiActiveZone.master
    boolean    -
  [N].datasourceSource.multiActiveZone.name
    string    -
  [N].datasourceSource.multiActiveZone.namespaceId
    string    -
  [N].datasourceSource.multiActiveZone.region
    string    -
  [N].datasourceSource.multiActiveZone.regionName
    string    -
  [N].datasourceSource.multiActiveZone.spec
    object    -
  [N].datasourceSource.multiActiveZone.type
    integer    -
  [N].datasourceSource.multiActiveZone.updated_date
    string    -
  [N].datasourceSource.multi_active_zone_id
    string    -
  [N].datasourceSource.name
    string    -
  [N].datasourceSource.namespace_id
    string    -
  [N].datasourceSource.spec.db_name
    string    -
  [N].datasourceSource.spec.instance_id
    string    -
  [N].datasourceSource.spec.instance_name
    string    -
  [N].datasourceSource.spec.instance_type
    string    -
  [N].datasourceSource.spec.password
    string    -
  [N].datasourceSource.spec.servers.[N].host
    string    -
  [N].datasourceSource.spec.servers.[N].port
    integer    -
  [N].datasourceSource.spec.username
    string    -
  [N].datasourceSource.type
    string    -
  [N].datasourceSource.updated_date
    string    -
  [N].datasourceTarget.created_date
    string    -
  [N].datasourceTarget.deletedDate
    string    -
  [N].datasourceTarget.description
    string    -
  [N].datasourceTarget.id
    string    -
  [N].datasourceTarget.key_hash
    string    -
  [N].datasourceTarget.multiActiveZone.availableZone.[N]
    array<string>    -
  [N].datasourceTarget.multiActiveZone.created_date
    string    -
  [N].datasourceTarget.multiActiveZone.description
    string    -
  [N].datasourceTarget.multiActiveZone.id
    string    -
  [N].datasourceTarget.multiActiveZone.master
    boolean    -
  [N].datasourceTarget.multiActiveZone.name
    string    -
  [N].datasourceTarget.multiActiveZone.namespaceId
    string    -
  [N].datasourceTarget.multiActiveZone.region
    string    -
  [N].datasourceTarget.multiActiveZone.regionName
    string    -
  [N].datasourceTarget.multiActiveZone.spec
    object    -
  [N].datasourceTarget.multiActiveZone.type
    integer    -
  [N].datasourceTarget.multiActiveZone.updated_date
    string    -
  [N].datasourceTarget.multi_active_zone_id
    string    -
  [N].datasourceTarget.name
    string    -
  [N].datasourceTarget.namespace_id
    string    -
  [N].datasourceTarget.spec.db_name
    string    -
  [N].datasourceTarget.spec.instance_id
    string    -
  [N].datasourceTarget.spec.instance_name
    string    -
  [N].datasourceTarget.spec.instance_type
    string    -
  [N].datasourceTarget.spec.password
    string    -
  [N].datasourceTarget.spec.servers.[N].host
    string    -
  [N].datasourceTarget.spec.servers.[N].port
    integer    -
  [N].datasourceTarget.spec.username
    string    -
  [N].datasourceTarget.type
    string    -
  [N].datasourceTarget.updated_date
    string    -
  [N].description
    string    -
  [N].detail
    string    -
  [N].id
    string    -
  [N].name
    string    -
  [N].namespace_id
    string    -
  [N].source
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
  [N].target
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
    "datasourceSource": {
      "created_date": "string",
      "deletedDate": "string",
      "description": "string",
      "id": "string",
      "key_hash": "string",
      "multiActiveZone": {
        "availableZone": [
          "string"
        ],
        "created_date": "string",
        "description": "string",
        "id": "string",
        "master": true,
        "name": "string",
        "namespaceId": "string",
        "region": "string",
        "regionName": "string",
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
        "password": "string",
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
    "datasourceTarget": {
      "created_date": "string",
      "deletedDate": "string",
      "description": "string",
      "id": "string",
      "key_hash": "string",
      "multiActiveZone": {
        "availableZone": [
          "string"
        ],
        "created_date": "string",
        "description": "string",
        "id": "string",
        "master": true,
        "name": "string",
        "namespaceId": "string",
        "region": "string",
        "regionName": "string",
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
        "password": "string",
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
    "description": "string",
    "detail": "string",
    "id": "string",
    "name": "string",
    "namespace_id": "string",
    "source": "string",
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
    "target": "string",
    "updated_date": "string"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
