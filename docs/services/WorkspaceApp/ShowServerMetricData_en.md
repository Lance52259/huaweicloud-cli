# ShowServerMetricData

Queries data (such as the CPU usage, memory usage, and period when a user is online) of a desktop in a time range (from 1 hour to 30 days). The data can be retained for up to 180 days.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `GET /v1/{{project_id}}/app-servers/metric-data/{{server_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_id
    required    string    path    Unique ID of a server.
  --end_time
    required    string    query    Monitoring end time. The value is in UTC format, for example, 2021-05-11T11:45:42.000Z.
  --start_time
    required    string    query    Monitoring start time. The value is in UTC format, for example, 2021-05-11T11:45:42.000Z.
  --metric_name
    optional    string    query    Monitoring metrics, for example, **cpu_util**. For details, see the following table. If **metric_name** is left empty, batch query is performed. | Metric                                  | Metric Name          | Monitored Object     | Monitoring Period || ------------------------------------- | ----------------- | ------------ | -------- || cpu_util                              | CPU usage         | ECS | 5 min    || mem_util                              | Memory usage        | ECS | 5 min    || disk_util_inband                      | Disk usage        | ECS | 5 min    || disk_read_bytes_rate                  | Disk read bandwidth        | ECS | 5 min    || disk_write_bytes_rate                 | Disk write bandwidth        | ECS | 5 min    || disk_read_requests_rate               | Disk read IOPS        | ECS | 5 min    || disk_write_requests_rate              | Disk write IOPS        | ECS | 5 min    || network_incoming_bytes_rate_inband    | Inband incoming rate  | ECS | 5 min    || network_outgoing_bytes_rate_inband    | Inband outgoing rate  | ECS | 5 min    || network_incoming_bytes_aggregate_rate | Outband incoming rate  | ECS | 5 min    || network_outgoing_bytes_aggregate_rate | Outband outgoing rate  | ECS | 5 min    |
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WorkspaceApp ShowServerMetricData --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp ShowServerMetricData --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value",
    "server_id": "value"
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
hcloud WorkspaceApp ShowServerMetricData --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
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
  ],
  "disk_read_bytes_rate": [
    {
      "average": 0.4832775919732441,
      "timestamp": 1618810632000
    }
  ],
  "disk_read_requests_rate": [
    {
      "average": 12.48,
      "timestamp": 1618812396000
    }
  ],
  "disk_util_inband": [
    {
      "average": 12.483050847457626,
      "timestamp": 1618812396000
    }
  ],
  "disk_write_bytes_rate": [
    {
      "average": 12.483050847457626,
      "timestamp": 1618812396000
    }
  ],
  "memory_info": [
    {
      "average": 12.501838235294118,
      "timestamp": 1618811203000
    },
    {
      "average": 12.483050847457626,
      "timestamp": 1618812396000
    }
  ],
  "network_incoming_bytes_aggregate_rate": [
    {
      "average": 158.4299674267101,
      "timestamp": 1618812396000
    }
  ],
  "network_outgoing_bytes_aggregate_rate": [
    {
      "average": 144.38275862068966,
      "timestamp": 1618812396000
    }
  ],
  "network_outgoing_bytes_rate_inband": [
    {
      "average": 170.5190311418685,
      "timestamp": 1618812396000
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
