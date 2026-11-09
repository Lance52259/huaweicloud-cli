# CreateMonitor

创建监控器

- 云服务：MAS（MAS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/instances/{{instance_id}}/monitors`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    -
  --application_id
    optional    string    body    -
  --created_date
    optional    string    body    -
  --id
    optional    string    body    -
  --instance_id
    optional    string    body    -
  --monitor_status_info.active
    optional    string    body    -
  --monitor_status_info.dc_status.{*}.dc_health
    optional    string    body    -
  --monitor_status_info.dc_status.{*}.dc_ready
    optional    string    body    -
  --monitor_status_info.dc_status.{*}.readable
    optional    string    body    -
  --monitor_status_info.dc_status.{*}.slaves.[N].dc_health
    optional    string    body    -
  --monitor_status_info.dc_status.{*}.slaves.[N].dc_ready
    optional    string    body    -
  --monitor_status_info.dc_status.{*}.slaves.[N].host
    optional    string    body    -
  --monitor_status_info.dc_status.{*}.writeable
    optional    string    body    -
  --monitor_status_info.monitor_close
    optional    string    body    -
  --name
    optional    string    body    -
  --open
    optional    boolean    body    -
  --spec.connection_timeout
    optional    integer    body    -
  --spec.db_names.[N]
    optional    array<string>    body    -
  --spec.drs.enable
    optional    boolean    body    -
  --spec.drs.endpoint
    optional    string    body    -
  --spec.drs.job-id
    optional    string    body    -
  --spec.drs.multi_active_zone_id
    optional    string    body    -
  --spec.drs.project-id
    optional    string    body    -
  --spec.engine
    optional    string    body    -
  --spec.health_check.fail.actions.[N].{*}
    optional    object    body    -
  --spec.health_check.fail.max-fail-times
    optional    integer    body    -
  --spec.health_check.interval
    optional    integer    body    -
  --spec.health_check.retry.actions.[N].{*}
    optional    object    body    -
  --spec.health_check.retry.backoff_algorithm
    optional    string    body    -
  --spec.health_check.retry.max_delay
    optional    integer    body    -
  --spec.health_check.retry.min_delay
    optional    integer    body    -
  --spec.monitordb
    optional    string    body    -
  --spec.monitordbs.[N]
    optional    array<string>    body    -
  --spec.notify.enable
    optional    boolean    body    -
  --spec.notify.endpoint
    optional    string    body    -
  --spec.notify.project-id
    optional    string    body    -
  --spec.notify.topic-urn
    optional    string    body    -
  --spec.open_switch
    optional    boolean    body    -
  --spec.password
    optional    string    body    -
  --spec.retry_interval
    optional    integer    body    -
  --spec.route_algorithm
    optional    string    body    -
  --spec.servers.{*}.azs
    optional    string    body    -
  --spec.servers.{*}.cloud
    optional    string    body    -
  --spec.servers.{*}.hosts
    optional    string    body    -
  --spec.servers.{*}.nodes.[N].host
    optional    string    body    -
  --spec.servers.{*}.nodes.[N].port
    optional    integer    body    -
  --spec.servers.{*}.nodes.[N].role
    optional    string    body    -
  --spec.servers.{*}.nodes.[N].server
    optional    string    body    -
  --spec.servers.{*}.parameters.auth_arguments
    optional    object    body    -
  --spec.servers.{*}.parameters.auth_type
    optional    string    body    -
  --spec.servers.{*}.parameters.headers.{*}
    optional    string    body    -
  --spec.servers.{*}.parameters.method
    optional    string    body    -
  --spec.servers.{*}.parameters.status-code
    optional    integer    body    -
  --spec.servers.{*}.parameters.url
    optional    string    body    -
  --spec.servers.{*}.password
    optional    string    body    -
  --spec.servers.{*}.protocol
    optional    string    body    -
  --spec.servers.{*}.region
    optional    string    body    -
  --spec.servers.{*}.type
    optional    string    body    -
  --spec.servers.{*}.username
    optional    string    body    -
  --spec.success_times
    optional    integer    body    -
  --spec.timeout
    optional    integer    body    -
  --spec.type
    optional    string    body    -
  --spec.user_name
    optional    string    body    -
  --spec.version
    optional    string    body    -
  --type
    optional    string    body    -
  --updated_date
    optional    string    body    -
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud MAS CreateMonitor --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MAS CreateMonitor --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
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
        {}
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
              "{*}": "value"
            }
          ],
          "max-fail-times": 0
        },
        "interval": 0,
        "retry": {
          "actions": [
            {
              "{*}": "value"
            }
          ],
          "backoff_algorithm": "string",
          "max_delay": 0,
          "min_delay": 0
        }
      },
      "monitordb": "string",
      "monitordbs": [
        {}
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
              "{*}": "value"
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
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud MAS CreateMonitor --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  application_id
    string    -
  created_date
    string    -
  id
    string    -
  instance_id
    string    -
  monitor_status_info.active
    string    -
  monitor_status_info.dc_status.{*}.dc_health
    string    -
  monitor_status_info.dc_status.{*}.dc_ready
    string    -
  monitor_status_info.dc_status.{*}.readable
    string    -
  monitor_status_info.dc_status.{*}.slaves.[N].dc_health
    string    -
  monitor_status_info.dc_status.{*}.slaves.[N].dc_ready
    string    -
  monitor_status_info.dc_status.{*}.slaves.[N].host
    string    -
  monitor_status_info.dc_status.{*}.writeable
    string    -
  monitor_status_info.monitor_close
    string    -
  name
    string    -
  open
    boolean    -
  spec.connection_timeout
    integer    -
  spec.db_names.[N]
    array<string>    -
  spec.drs.enable
    boolean    -
  spec.drs.endpoint
    string    -
  spec.drs.job-id
    string    -
  spec.drs.multi_active_zone_id
    string    -
  spec.drs.project-id
    string    -
  spec.engine
    string    -
  spec.health_check.fail.actions.[N].{*}
    object    -
  spec.health_check.fail.max-fail-times
    integer    -
  spec.health_check.interval
    integer    -
  spec.health_check.retry.actions.[N].{*}
    object    -
  spec.health_check.retry.backoff_algorithm
    string    -
  spec.health_check.retry.max_delay
    integer    -
  spec.health_check.retry.min_delay
    integer    -
  spec.monitordb
    string    -
  spec.monitordbs.[N]
    array<string>    -
  spec.notify.enable
    boolean    -
  spec.notify.endpoint
    string    -
  spec.notify.project-id
    string    -
  spec.notify.topic-urn
    string    -
  spec.open_switch
    boolean    -
  spec.password
    string    -
  spec.retry_interval
    integer    -
  spec.route_algorithm
    string    -
  spec.servers.{*}.azs
    string    -
  spec.servers.{*}.cloud
    string    -
  spec.servers.{*}.hosts
    string    -
  spec.servers.{*}.nodes.[N].host
    string    -
  spec.servers.{*}.nodes.[N].port
    integer    -
  spec.servers.{*}.nodes.[N].role
    string    -
  spec.servers.{*}.nodes.[N].server
    string    -
  spec.servers.{*}.parameters.auth_arguments
    object    -
  spec.servers.{*}.parameters.auth_type
    string    -
  spec.servers.{*}.parameters.headers.{*}
    string    -
  spec.servers.{*}.parameters.method
    string    -
  spec.servers.{*}.parameters.status-code
    integer    -
  spec.servers.{*}.parameters.url
    string    -
  spec.servers.{*}.password
    string    -
  spec.servers.{*}.protocol
    string    -
  spec.servers.{*}.region
    string    -
  spec.servers.{*}.type
    string    -
  spec.servers.{*}.username
    string    -
  spec.success_times
    integer    -
  spec.timeout
    integer    -
  spec.type
    string    -
  spec.user_name
    string    -
  spec.version
    string    -
  type
    string    -
  updated_date
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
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
```
### 成功响应示例（HTTP 201）

```json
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
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "requestId": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
