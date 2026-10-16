# GetInstancesOpsMetricNames

Query the instance CES monitoring metric name list

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/ops/metric-names`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Description**：
    
    Language type.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    - en-us
    - zh-cn
    
    **Default**：
    
    en-us。
  --instance_id
    required    string    path    **Description**：
    
    Instance ID, which is the unique identifier of an instance.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    None.
    
    **Default**：
    
    None.
  --metric_group
    required    string    query    **Description**：
    
    Monitoring metric group name.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    - realtimeMetric (Real-time metrics)
    - highRequest (High request metrics)
    - slowSql (Slow SQL metrics)
    - lockWait (Lock wait metrics)
    - diskLimit (Disk limit metrics)
    - memoryLimit (Memory limit metrics)
    - importantMetric (Important metrics)
    
    **Default**：
    
    None.
```

## Examples

```bash
hcloud RDS GetInstancesOpsMetricNames --cli-profile=profileName --project_id=value --instance_id=value --metric_group=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "dim": "rds_cluster_id",
  "metrics": [
    {
      "filter": "average",
      "metric": "rds001_cpu_util",
      "name": "cpu_usage"
    },
    {
      "filter": "average",
      "metric": "rds007_conn_active_count",
      "name": "active_connections"
    },
    {
      "filter": "average",
      "metric": "rds008_qps",
      "name": "qps"
    },
    {
      "filter": "average",
      "metric": "rds009_tps",
      "name": "tps"
    },
    {
      "filter": "average",
      "metric": "rds013_innodb_reads",
      "name": "InnoDB_read_throughput"
    },
    {
      "filter": "average",
      "metric": "rds014_innodb_writes",
      "name": "InnoDB_write_throughput"
    },
    {
      "filter": "average",
      "metric": "rds_long_transaction",
      "name": "long_transaction_metrics"
    },
    {
      "filter": "average",
      "metric": "rds049_disk_read_throughput",
      "name": "disk_read_throughput"
    },
    {
      "filter": "average",
      "metric": "rds050_disk_write_throughput",
      "name": "disk_write_throughput"
    },
    {
      "filter": "average",
      "metric": "rds074_slow_queries",
      "name": "number_of_slow_SQL"
    }
  ],
  "namespace": "SYS.RDS"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
