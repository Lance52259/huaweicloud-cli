# ShowPartitionMetrics

This API is used to query the monitoring data of a specified partition of a stream.

- Service: DIS (DIS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/streams/{{stream_name}}/partitions/{{partition_id}}/metrics`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --partition_id
    required    string    path    Partition ID.Two partition ID formats are available:- shardId-0000000000- 0For example, if a stream has three partitions, the partition IDs are **0**, **1**, and **2**, or **shardId-0000000000**, **shardId-0000000001**, and **shardId-0000000002**.
  --stream_name
    required    string    path    Stream name
  --end_time
    required    integer    query    Monitoring end time, which is a 10-digit timestamp
  --start_time
    required    integer    query    Monitoring start time, which is a 10-digit timestamp
  --label
    optional    string    query    Partition monitoring metric. (Either **label** or **label_list** must be specified. If both **label_list** and **label** exist, **label_list** is used.)
    
    - **total_put_bytes_per_partition**: total input traffic in a partition (byte)
    - **total_get_bytes_per_partition**: total output traffic in a partition (byte)
    - **total_put_records_per_partition**: total number of input records in a partition
    - **total_get_records_per_partition**: total number of output records in a partition
  --label_list
    optional    string    query    List of labels separated by commas (,) to query multiple labels in batches. (Either **label** or **label_list** must be specified. If both **label_list** and **label** exist, **label_list** is used.)
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DIS ShowPartitionMetrics --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DIS ShowPartitionMetrics --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "partition_id": "value",
    "project_id": "value",
    "stream_name": "value"
  },
  "query": {
    "end_time": 1,
    "label": "value",
    "label_list": "value",
    "start_time": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DIS ShowPartitionMetrics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  metrics.dataPoints.[N].timestamp
    integer    Timestamp
  metrics.dataPoints.[N].value
    integer    Monitoring value corresponding to the timestamp
  metrics.label
    string    Monitoring metric
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
