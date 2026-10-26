# ShowDesktopMonitorData

Queries data (such as the CPU usage, memory usage, and period when a user is online) of a desktop in a time range (from 1 hour to 30 days). The data can be retained for up to 180 days.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/desktop-monitor/{{desktop_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --desktop_id
    required    string    path    Desktop ID.
  --end_time
    required    string    query    Monitoring end time: The value is in UTC format, for example, 2021-05-11T11:45:42Z.
  --start_time
    required    string    query    Monitoring start time: The value is in UTC format, for example, 2021-05-11T11:45:42Z.
  --metric_name
    optional    string    query    Monitoring metrics, for example, **cpu_util**. For details, see the following table. If **metric_name** is left blank, batch query will be performed.| Metric                                  | Metric Name          | Monitored Object     | Monitoring Period || ------------------------------------- | ----------------- | ------------ | -------- || cpu_util                              | CPU usage         |    Workspace    | 5 min    || mem_util                              | Memory usage        |    Workspace    | 5 min    || disk_util_inband                      | Disk usage        |    Workspace    | 5 min    || disk_read_bytes_rate                  | Disk read bandwidth        |    Workspace    | 5 min    || disk_write_bytes_rate                 | Disk write bandwidth        |    Workspace    | 5 min    || disk_read_requests_rate               | Disk read IOPS        |    Workspace    | 5 min    || disk_write_requests_rate              | Disk write IOPS        |    Workspace    | 5 min    || network_incoming_bytes_rate_inband    | Inband incoming rate  |    Workspace    | 5 min    || network_outgoing_bytes_rate_inband    | Inband outgoing rate  |    Workspace    | 5 min    || network_incoming_bytes_aggregate_rate | Outband incoming rate  |    Workspace    | 5 min    || network_outgoing_bytes_aggregate_rate | Outband outgoing rate  |    Workspace    | 5 min    || network_vm_connections                | Number of network connections        |    Workspace    | 5 min    || cpu_credit_usage                      | CPU credit usage     |    Workspace    | 5 min    || cpu_credit_balance                    | Accumulated CPU credits     |    Workspace    | 5 min    || cpu_surplus_credit_balance            | Accumulated CPU surplus credits |    Workspace    | 5 min    || cpu_surplus_credit_charged            | CPU surplus credits charged |    Workspace    | 5 min    || user_online_info                      | User online information      |    Workspace    | -        |
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ShowDesktopMonitorData --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ShowDesktopMonitorData --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "desktop_id": "value",
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "metric_name": "value",
    "start_time": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ShowDesktopMonitorData --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  user_online_info.[N]
    array<string>    User online status in desktop monitoring data.
  online_status
    integer    Desktop login status. If the online information is empty, the login status can be **0** (not logged in to), **1** (logging in), or **2** (logged in to).
  cpu_info.[N].average
    number    Average value.
  cpu_info.[N].timestamp
    integer    Timestamp.
  memory_info.[N].average
    number    Average value.
  memory_info.[N].timestamp
    integer    Timestamp.
  disk_util_inband.[N].average
    number    Average value.
  disk_util_inband.[N].timestamp
    integer    Timestamp.
  disk_read_bytes_rate.[N].average
    number    Average value.
  disk_read_bytes_rate.[N].timestamp
    integer    Timestamp.
  disk_write_bytes_rate.[N].average
    number    Average value.
  disk_write_bytes_rate.[N].timestamp
    integer    Timestamp.
  disk_read_requests_rate.[N].average
    number    Average value.
  disk_read_requests_rate.[N].timestamp
    integer    Timestamp.
  disk_write_requests_rate.[N].average
    number    Average value.
  disk_write_requests_rate.[N].timestamp
    integer    Timestamp.
  network_incoming_bytes_rate_inband.[N].average
    number    Average value.
  network_incoming_bytes_rate_inband.[N].timestamp
    integer    Timestamp.
  network_outgoing_bytes_rate_inband.[N].average
    number    Average value.
  network_outgoing_bytes_rate_inband.[N].timestamp
    integer    Timestamp.
  network_incoming_bytes_aggregate_rate.[N].average
    number    Average value.
  network_incoming_bytes_aggregate_rate.[N].timestamp
    integer    Timestamp.
  network_outgoing_bytes_aggregate_rate.[N].average
    number    Average value.
  network_outgoing_bytes_aggregate_rate.[N].timestamp
    integer    Timestamp.
  network_vm_connections.[N].average
    number    Average value.
  network_vm_connections.[N].timestamp
    integer    Timestamp.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cpu_info": [
    {
      "average": 0.4832775919732441,
      "timestamp": 1618810632000
    },
    {
      "average": 0.4832775919732441,
      "timestamp": 1618810931000
    },
    {
      "average": 0.5018382352941176,
      "timestamp": 1618811203000
    },
    {
      "average": 0.4830508474576271,
      "timestamp": 1618812396000
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
