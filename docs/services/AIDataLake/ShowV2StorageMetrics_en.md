# ShowV2StorageMetrics

Show Storage Metrics data. This API is synchronous, with no companion API or special scenarios.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `POST /v2/workspaces/{{workspace_id}}/storages/metrics`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --workspace_id
    required    string    path    **Parameter Description**: Workspace ID. 
    **Constraints**: N/A. 
    **Value Range**: Length is 32-36 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
    **Default Value**: N/A.
  --[N].end_time
    optional    integer    body    **Parameter Description**: End time.
    **Constraints**: N/A.
    **Value Range**: Timestamp, in seconds.
    **Default Value**: N/A.
  --[N].filter
    optional    string    body    **Parameter Description**: Data aggregation method. 
    **Constraints**: N/A.
    **Value Range**: 
      - average: Average.
      - variance: Variance.
      - min: Minimum.
      - max: Maximum.
      - sum: Sum.
    **Default Value**: average。
  --[N].metrics.[N]
    optional    array<string>    body    **Parameter Description**: Metric name.
    **Value Range**: 
      - client_connections: Client connection count.
      - total_io_bytes: Total bandwidth.
      - iops：IOPS。
      - used_capacity: Used capacity.
      - used_capacity_percent: Capacity usage rate.
      - data_read_io_bytes: Read bandwidth.
      - data_write_io_bytes: Write bandwidth.
      - metadata_io_bytes: Metadata read/write bandwidth.
      - used_inode: Used inode count.
      - used_inode_percent: Inode usage rate.
  --[N].start_time
    optional    integer    body    **Parameter Description**: Start time.
    **Constraints**: N/A.
    **Value Range**: Timestamp, in seconds.
    **Default Value**: N/A.
  --[N].step
    optional    integer    body    **Parameter Description**: Query time step.
    **Constraints**: N/A.
    **Value Range**: In seconds.
      - 60: One point per minute.
      - 3600: One point per hour.
      - 86400: One point per day.
    **Default Value**: 60。
  --[N].storage_id
    optional    string    body    **Parameter Description**: Storage resource ID.
    **Value Range**: Length is 1-64 characters, combination of English letters, numbers and hyphens.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AIDataLake ShowV2StorageMetrics --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AIDataLake ShowV2StorageMetrics --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "end_time": 1630386780,
    "filter": "max",
    "metrics": [
      {}
    ],
    "start_time": 1630386780,
    "step": 60,
    "storage_id": "string"
  },
  "path": {
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AIDataLake ShowV2StorageMetrics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].storage_id
    string    **Parameter Description**: Storage resource pool ID.
  [N].metrics.[N].unit
    string    **Parameter Description**: Metric unit.
    **Value Range**: 
      - Count: Count.
      - Byte/s: Bytes per second.
      - Byte: Byte.
      - %: Percentage.
  [N].metrics.[N].datapoints.[N].value
    number    **Parameter Description**: Metric value.
    **Value Range**: N/A.
  [N].metrics.[N].datapoints.[N].timestamp
    integer    **Parameter Description**: Data time (seconds).
    **Value Range**: N/A.
  [N].metrics.[N].metric_name
    string    **Parameter Description**: Metric name.
    **Value Range**: 
      - client_connections: Client connection count.
      - iops：IOPS。
      - total_io_bytes: Total bandwidth statistics.
      - data_read_io_bytes: Read bandwidth statistics.
      - data_write_io_bytes: Write bandwidth statistics.
      - metadata_io_bytes: Metadata read/write bandwidth statistics.
      - used_capacity: Capacity usage statistics.
      - used_capacity_percent: Capacity usage rate statistics.
      - used_inode: Inode usage statistics.
      - used_inode_percent: Inode usage rate statistics.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "metrics": [
      {
        "datapoints": [
          {
            "timestamp": 1781675340,
            "value": 20.5
          }
        ],
        "metric_name": "client_connections",
        "unit": "Count"
      }
    ],
    "storage_id": "2d9c91ce-5afc-4fd5-93de-8509909fd49c"
  }
]
```
### Error response example (HTTP 400)

```json
{
  "error_code": "AIDataLake.00010151",
  "error_msg": "Parameter value is invalid.",
  "solution_msg": "Please input valid parameter value."
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "AIDataLake.01011003",
  "error_msg": "auth token not exists in header",
  "solution_msg": "Please check if auth token is included in the request header."
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "AIDataLake.01011005",
  "error_msg": "current account has no permission",
  "solution_msg": "Please connect administrators to add permission."
}
```
### Error response example (HTTP 408)

```json
{
  "error_code": "common.00000408",
  "error_msg": "timeout exception occurred",
  "solution_msg": "Try again later. If the problem persists, contact technical support"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "AIDataLake.01010001",
  "error_msg": "Internal system error",
  "solution_msg": "Contact operations for analysis."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
