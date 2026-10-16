# ShowMetricNamesSupport

多节点单指标支持指标信息

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/metric-names/support`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
```

## 请求示例

```bash
hcloud DAS ShowMetricNamesSupport --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  support_metric_names.[N].datastore_type.[N]
    array<string>    数据库类型
  support_metric_names.[N].metric_name
    string    指标名称
  support_metric_names.[N].unit
    string    单位
  support_metric_names.[N].description
    string    描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "support_metric_names": [
    {
      "datastore_type": [
        "MySQL",
        "MariaDB",
        "GaussDB(for MySQL)",
        "DDM"
      ],
      "description": "Number of slow SQL statements",
      "metric_name": "slow_queries",
      "unit": "count/min"
    },
    {
      "datastore_type": [
        "MySQL",
        "MariaDB",
        "PostgreSQL",
        "GaussDB(for MySQL)",
        "GaussDB(openGauss)",
        "SQLServer",
        "DDM"
      ],
      "description": "memory usage",
      "metric_name": "mem_usage",
      "unit": "%"
    },
    {
      "datastore_type": [
        "MySQL",
        "MariaDB",
        "PostgreSQL",
        "GaussDB(for MySQL)"
      ],
      "description": "Number of active connections",
      "metric_name": "conn_active_count",
      "unit": "count"
    },
    {
      "datastore_type": [
        "MySQL",
        "MariaDB",
        "PostgreSQL",
        "GaussDB(for MySQL)",
        "GaussDB(openGauss)",
        "SQLServer",
        "DDM"
      ],
      "description": "Disk Usage",
      "metric_name": "disk_usage",
      "unit": "%"
    },
    {
      "datastore_type": [
        "MySQL",
        "MariaDB"
      ],
      "description": "Total Connections",
      "metric_name": "conn_count",
      "unit": "count"
    },
    {
      "datastore_type": [
        "GaussDB(for MySQL)",
        "SQLServer"
      ],
      "description": "Disk Usage Size",
      "metric_name": "data_disk_used_size",
      "unit": "GB"
    },
    {
      "datastore_type": [
        "MySQL",
        "MariaDB",
        "PostgreSQL",
        "GaussDB(for MySQL)",
        "GaussDB(openGauss)",
        "SQLServer",
        "DDM"
      ],
      "description": "CPU usage",
      "metric_name": "cpu_usage",
      "unit": "%"
    },
    {
      "datastore_type": [
        "MySQL",
        "MariaDB"
      ],
      "description": "Binlog disk usage",
      "metric_name": "binlog_usage",
      "unit": "%"
    },
    {
      "datastore_type": [
        "MySQL",
        "MariaDB",
        "PostgreSQL",
        "GaussDB(for MySQL)",
        "SQLServer"
      ],
      "description": "Replication latency",
      "metric_name": "replication_delay",
      "unit": "s"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
