# ListMonitors

查询监控器列表

- 云服务：MAS（MAS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/instances/{{instance_id}}/monitors`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    -
  --application_id
    optional    string    query    application_id
  --limit
    optional    integer    query    分页参数-每页显示条数
  --monitor_id
    optional    string    query    monitor_id
  --monitor_name
    optional    string    query    monitor_name
  --offset
    optional    integer    query    分页参数-偏移量
  --sortDir
    optional    string    query    -
  --sortKey
    optional    string    query    -
  --type
    optional    string    query    type
```

## 请求示例

1. 执行 `hcloud MAS ListMonitors --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MAS ListMonitors --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "application_id": "value",
    "limit": 1,
    "monitor_id": "value",
    "monitor_name": "value",
    "offset": 1,
    "sortDir": "value",
    "sortKey": "value",
    "type": "value"
  }
}
```

```bash
hcloud MAS ListMonitors --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    -
  data.[N].application_id
    string    -
  data.[N].created_date
    string    -
  data.[N].id
    string    -
  data.[N].instance_id
    string    -
  data.[N].monitor_status_info.active
    string    -
  data.[N].monitor_status_info.dc_status.{*}.dc_health
    string    -
  data.[N].monitor_status_info.dc_status.{*}.dc_ready
    string    -
  data.[N].monitor_status_info.dc_status.{*}.readable
    string    -
  data.[N].monitor_status_info.dc_status.{*}.slaves.[N].dc_health
    string    -
  data.[N].monitor_status_info.dc_status.{*}.slaves.[N].dc_ready
    string    -
  data.[N].monitor_status_info.dc_status.{*}.slaves.[N].host
    string    -
  data.[N].monitor_status_info.dc_status.{*}.writeable
    string    -
  data.[N].monitor_status_info.monitor_close
    string    -
  data.[N].name
    string    -
  data.[N].open
    boolean    -
  data.[N].spec.connection_timeout
    integer    -
  data.[N].spec.db_names.[N]
    array<string>    -
  data.[N].spec.drs.enable
    boolean    -
  data.[N].spec.drs.endpoint
    string    -
  data.[N].spec.drs.job-id
    string    -
  data.[N].spec.drs.multi_active_zone_id
    string    -
  data.[N].spec.drs.project-id
    string    -
  data.[N].spec.engine
    string    -
  data.[N].spec.health_check.fail.actions.[N].{*}
    object    -
  data.[N].spec.health_check.fail.max-fail-times
    integer    -
  data.[N].spec.health_check.interval
    integer    -
  data.[N].spec.health_check.retry.actions.[N].{*}
    object    -
  data.[N].spec.health_check.retry.backoff_algorithm
    string    -
  data.[N].spec.health_check.retry.max_delay
    integer    -
  data.[N].spec.health_check.retry.min_delay
    integer    -
  data.[N].spec.monitordb
    string    -
  data.[N].spec.monitordbs.[N]
    array<string>    -
  data.[N].spec.notify.enable
    boolean    -
  data.[N].spec.notify.endpoint
    string    -
  data.[N].spec.notify.project-id
    string    -
  data.[N].spec.notify.topic-urn
    string    -
  data.[N].spec.open_switch
    boolean    -
  data.[N].spec.password
    string    -
  data.[N].spec.retry_interval
    integer    -
  data.[N].spec.route_algorithm
    string    -
  data.[N].spec.servers.{*}.azs
    string    -
  data.[N].spec.servers.{*}.cloud
    string    -
  data.[N].spec.servers.{*}.hosts
    string    -
  data.[N].spec.servers.{*}.nodes.[N].host
    string    -
  data.[N].spec.servers.{*}.nodes.[N].port
    integer    -
  data.[N].spec.servers.{*}.nodes.[N].role
    string    -
  data.[N].spec.servers.{*}.nodes.[N].server
    string    -
  data.[N].spec.servers.{*}.parameters.auth_arguments
    object    -
  data.[N].spec.servers.{*}.parameters.auth_type
    string    -
  data.[N].spec.servers.{*}.parameters.headers.{*}
    string    -
  data.[N].spec.servers.{*}.parameters.method
    string    -
  data.[N].spec.servers.{*}.parameters.status-code
    integer    -
  data.[N].spec.servers.{*}.parameters.url
    string    -
  data.[N].spec.servers.{*}.password
    string    -
  data.[N].spec.servers.{*}.protocol
    string    -
  data.[N].spec.servers.{*}.region
    string    -
  data.[N].spec.servers.{*}.type
    string    -
  data.[N].spec.servers.{*}.username
    string    -
  data.[N].spec.success_times
    integer    -
  data.[N].spec.timeout
    integer    -
  data.[N].spec.type
    string    -
  data.[N].spec.user_name
    string    -
  data.[N].spec.version
    string    -
  data.[N].type
    string    -
  data.[N].updated_date
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "data": [
    {
      "application_id": "string",
      "created_date": "string",
      "id": "string",
      "instance_id": "string",
      "monitor_status_info": {
        "active": "string",
        "dc_status": {
          "{*}": {
            "dc_health": "string",
            "dc_ready": "string",
            "readable": "string",
            "slaves": [
              {
                "dc_health": "string",
                "dc_ready": "string",
                "host": "string"
              }
            ],
            "writeable": "string"
          }
        },
        "monitor_close": "string"
      },
      "name": "string",
      "open": true,
      "spec": {
        "connection_timeout": 0,
        "db_names": [
          "string"
        ],
        "drs": {
          "enable": true,
          "endpoint": "string",
          "job-id": "string",
          "multi_active_zone_id": "string",
          "project-id": "string"
        },
        "engine": "string",
        "health_check": {
          "fail": {
            "actions": [
              {
                "{*}": {}
              }
            ],
            "max-fail-times": 0
          },
          "interval": 0,
          "retry": {
            "actions": [
              {
                "{*}": {}
              }
            ],
            "backoff_algorithm": "string",
            "max_delay": 0,
            "min_delay": 0
          }
        },
        "monitordb": "string",
        "monitordbs": [
          "string"
        ],
        "notify": {
          "enable": true,
          "endpoint": "string",
          "project-id": "string",
          "topic-urn": "string"
        },
        "open_switch": true,
        "password": "string",
        "retry_interval": 0,
        "route_algorithm": "string",
        "servers": {
          "{*}": {
            "azs": "string",
            "cloud": "string",
            "hosts": "string",
            "nodes": [
              {
                "host": "string",
                "port": 0,
                "role": "string",
                "server": "string"
              }
            ],
            "parameters": {
              "auth_arguments": {},
              "auth_type": "string",
              "headers": {
                "{*}": "string"
              },
              "method": "string",
              "status-code": 0,
              "url": "string"
            },
            "password": "string",
            "protocol": "string",
            "region": "string",
            "type": "string",
            "username": "string"
          }
        },
        "success_times": 0,
        "timeout": 0,
        "type": "string",
        "user_name": "string",
        "version": "string"
      },
      "type": "string",
      "updated_date": "string"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
