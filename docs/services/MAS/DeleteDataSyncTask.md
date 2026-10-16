# DeleteDataSyncTask

删除数据同步任务

- 云服务：MAS（MAS）
- 接口版本：v1
- 请求方式：`DELETE /v1/{{project_id}}/namespaces/{{namespace_id}}/data-sync/{{id}}`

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
hcloud MAS DeleteDataSyncTask --cli-profile=profileName --project_id=value --id=value --namespace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  created_date
    string    -
  datasourceSource.created_date
    string    -
  datasourceSource.deletedDate
    string    -
  datasourceSource.description
    string    -
  datasourceSource.id
    string    -
  datasourceSource.key_hash
    string    -
  datasourceSource.multiActiveZone.availableZone.[N]
    array<string>    -
  datasourceSource.multiActiveZone.created_date
    string    -
  datasourceSource.multiActiveZone.description
    string    -
  datasourceSource.multiActiveZone.id
    string    -
  datasourceSource.multiActiveZone.master
    boolean    -
  datasourceSource.multiActiveZone.name
    string    -
  datasourceSource.multiActiveZone.namespaceId
    string    -
  datasourceSource.multiActiveZone.region
    string    -
  datasourceSource.multiActiveZone.regionName
    string    -
  datasourceSource.multiActiveZone.spec
    object    -
  datasourceSource.multiActiveZone.type
    integer    -
  datasourceSource.multiActiveZone.updated_date
    string    -
  datasourceSource.multi_active_zone_id
    string    -
  datasourceSource.name
    string    -
  datasourceSource.namespace_id
    string    -
  datasourceSource.spec.db_name
    string    -
  datasourceSource.spec.instance_id
    string    -
  datasourceSource.spec.instance_name
    string    -
  datasourceSource.spec.instance_type
    string    -
  datasourceSource.spec.password
    string    -
  datasourceSource.spec.servers.[N].host
    string    -
  datasourceSource.spec.servers.[N].port
    integer    -
  datasourceSource.spec.username
    string    -
  datasourceSource.type
    string    -
  datasourceSource.updated_date
    string    -
  datasourceTarget.created_date
    string    -
  datasourceTarget.deletedDate
    string    -
  datasourceTarget.description
    string    -
  datasourceTarget.id
    string    -
  datasourceTarget.key_hash
    string    -
  datasourceTarget.multiActiveZone.availableZone.[N]
    array<string>    -
  datasourceTarget.multiActiveZone.created_date
    string    -
  datasourceTarget.multiActiveZone.description
    string    -
  datasourceTarget.multiActiveZone.id
    string    -
  datasourceTarget.multiActiveZone.master
    boolean    -
  datasourceTarget.multiActiveZone.name
    string    -
  datasourceTarget.multiActiveZone.namespaceId
    string    -
  datasourceTarget.multiActiveZone.region
    string    -
  datasourceTarget.multiActiveZone.regionName
    string    -
  datasourceTarget.multiActiveZone.spec
    object    -
  datasourceTarget.multiActiveZone.type
    integer    -
  datasourceTarget.multiActiveZone.updated_date
    string    -
  datasourceTarget.multi_active_zone_id
    string    -
  datasourceTarget.name
    string    -
  datasourceTarget.namespace_id
    string    -
  datasourceTarget.spec.db_name
    string    -
  datasourceTarget.spec.instance_id
    string    -
  datasourceTarget.spec.instance_name
    string    -
  datasourceTarget.spec.instance_type
    string    -
  datasourceTarget.spec.password
    string    -
  datasourceTarget.spec.servers.[N].host
    string    -
  datasourceTarget.spec.servers.[N].port
    integer    -
  datasourceTarget.spec.username
    string    -
  datasourceTarget.type
    string    -
  datasourceTarget.updated_date
    string    -
  description
    string    -
  detail
    string    -
  id
    string    -
  name
    string    -
  namespace_id
    string    -
  source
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
  target
    string    -
  updated_date
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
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
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "requestId": "string"
}
```
### 错误响应示例（HTTP 405）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "requestId": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
