# ShowMonitorData

This API is used to obtain task monitoring data.
- This API is not available for Cassandra DR.

- Service: DRS (DRS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/jobs/{{job_id}}/monitor-data`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --job_id
    required    string    path    Task ID.
```

## Examples

```bash
hcloud DRS ShowMonitorData/v5 --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  bandwidth
    string    EIP bandwidth, in MB/s.
  is_src_normal
    boolean    Whether the source database connection is normal.
  is_dst_normal
    boolean    Whether the destination database connection is normal.
  src_offset
    string    Offset of the source database.
  node_offset
    string    Offset of the replication instance.
  dst_offset
    string    Offset of the destination database.
  src_delay
    integer    Delay of the source database.
  dst_delay
    integer    Delay of the destination database.
  src_rps
    string    Source database RPS.
  src_io
    string    Source database I/O.
  dst_rps
    string    Destination database RPS.
  dst_io
    string    Destination database I/O.
  trans_data
    string    Amount of data to be migrated. Unit: MB
  trans_lines
    string    Number of rows to be migrated.
  used_volumes
    string    Storage space usage. Unit: GB
  used_memory
    string    Memory usage Unit: MB
  used_cpu_percent
    string    CPU usage.
  node_volume_size
    integer    Total size of the node disk. Unit: GB
  node_memory_size
    integer    Total size of the node memory. Unit: MB
  update_time
    string    Update time.
  apply_rate
    integer    Synchronization speed. Unit: byte/s
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apply_rate": 0,
  "bandwidth": "37",
  "dst_delay": 0,
  "dst_io": "0.0",
  "dst_offset": "mysql-bin.000646:196",
  "dst_rps": "0",
  "is_dst_normal": true,
  "is_src_normal": true,
  "node_memory_size": 8192,
  "node_offset": "mysql-bin.000646:196",
  "node_volume_size": 500,
  "sr_delay": 0,
  "sr_offset": "mysql-bin.000646:196",
  "src_io": "0.0",
  "src_rps": "0",
  "trans_data": "0",
  "trans_lines": "29",
  "update_time": "2023-07-19T03:09:25Z",
  "used_cpu_percent": "1.4",
  "used_memory": "2124",
  "used_volumes": "4"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
