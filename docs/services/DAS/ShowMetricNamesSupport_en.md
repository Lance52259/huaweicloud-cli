# ShowMetricNamesSupport

Indicator information supported by a single indicator on multiple nodes

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/metric-names/support`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
```

## Examples

```bash
hcloud DAS ShowMetricNamesSupport --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  support_metric_names.[N].datastore_type.[N]
    array<string>    Database type
  support_metric_names.[N].metric_name
    string    metric name
  support_metric_names.[N].unit
    string    unit
  support_metric_names.[N].description
    string    description
```

## Output Examples

### Successful response example (HTTP 200)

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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
