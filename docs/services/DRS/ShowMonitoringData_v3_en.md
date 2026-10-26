# ShowMonitoringData

This API is used to query DR monitoring data based on the task ID.

- Service: DRS (DRS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/jobs/disaster-recovery-monitoring-data`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --jobs.[N]
    required    array<string>    body    Task query request body.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS ShowMonitoringData/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS ShowMonitoringData/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "jobs": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DRS ShowMonitoringData/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  results.[N].id
    string    Task ID.
  results.[N].data_guard_minitor.bandwidth
    string    Bandwidth.
  results.[N].data_guard_minitor.cpuUsed_percent
    string    CPU usage.
  results.[N].data_guard_minitor.dst_delay
    integer    Delay of the destination database.
  results.[N].data_guard_minitor.dst_io
    string    Target I/O.
  results.[N].data_guard_minitor.dst_normal
    boolean    Connection status of the destination database.
  results.[N].data_guard_minitor.dst_offset
    string    OffSet of the destination database.
  results.[N].data_guard_minitor.dst_rps
    string    Target RPS.
  results.[N].data_guard_minitor.mem_used_inMB
    string    Memory usage.
  results.[N].data_guard_minitor.node_mem_inMB
    integer    Total size of the node memory.
  results.[N].data_guard_minitor.node_offset
    string    OffSet of the replication instance.
  results.[N].data_guard_minitor.node_volume_inGB
    integer    Total size of the node disk.
  results.[N].data_guard_minitor.sr_delay
    integer    Delay of the source database.
  results.[N].data_guard_minitor.sr_offset
    string    OffSet of the source database.
  results.[N].data_guard_minitor.src_io
    string    Source I/O.
  results.[N].data_guard_minitor.src_normal
    boolean    Connection status of the source database.
  results.[N].data_guard_minitor.src_rps
    string    Source RPS.
  results.[N].data_guard_minitor.trans_inMB
    string    Amount of migrated data
  results.[N].data_guard_minitor.trans_lines
    string    Number of rows to be migrated.
  results.[N].data_guard_minitor.volume_used_inGB
    string    Disk usage.
  results.[N].data_guard_minitor.migration_bytes_per_second
    integer    Size of bytes migrated per second.
  count
    integer    Total records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "results": [
    {
      "data_guard_minitor": {
        "bandwidth": "37",
        "cpuUsed_percent": "1.4",
        "dst_delay": 81046806,
        "dst_io": "0.0",
        "dst_normal": true,
        "dst_offset": "N/A",
        "dst_rps": "0",
        "mem_used_inMB": "2166",
        "migration_bytes_per_second": 789456,
        "node_mem_inMB": 8192,
        "node_offset": "mysql-bin.000445:191",
        "node_volume_inGB": 100,
        "sr_delay": 0,
        "sr_offset": "mysql-bin.000445:191",
        "src_io": "0.0",
        "src_normal": true,
        "src_rps": "0",
        "trans_inMB": "0",
        "trans_lines": "0",
        "volume_used_inGB": "5"
      },
      "id": "b683ea69-a29c-456f-952f-2b682180jb52"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
