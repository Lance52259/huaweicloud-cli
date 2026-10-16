# ShowConsumerState

This API is used to query the consumption status of an app.

- Service: DIS (DIS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apps/{{app_name}}/streams/{{stream_name}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app_name
    required    string    path    Name of the app to be queried
  --stream_name
    required    string    path    Name of the stream to be queried
  --checkpoint_type
    required    string    query    Type of the checkpoint.
    
    - **LAST_READ**: Only sequence numbers are recorded in databases.
  --limit
    optional    integer    query    Max. number of partitions to list in a single API call. The minimum value is 1 and the maximum value is 1,000. The default value is 100.
  --start_partition_id
    optional    string    query    Name of the partition to start the partition list with. The returned partition list does not contain this partition.
```

## Examples

1. Run `hcloud DIS ShowConsumerState --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DIS ShowConsumerState --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "app_name": "value",
    "project_id": "value",
    "stream_name": "value"
  },
  "query": {
    "checkpoint_type": "value",
    "limit": 1,
    "start_partition_id": "value"
  }
}
```

```bash
hcloud DIS ShowConsumerState --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  has_more
    boolean    Whether there are more matching consumer applications.
    
    - **true**: yes
    - **false**: no
  stream_name
    string    Name of the stream to be queried
  app_name
    string    Name of the consumer application to be queried
  partition_consuming_states.[N].partition_id
    string    Partition identifier of the stream.Two partition ID formats are available:- shardId-0000000000- 0For example, if a stream has three partitions, the partition IDs are **0**, **1**, and **2**, or **shardId-0000000000**, **shardId-0000000001**, and **shardId-0000000002**.
  partition_consuming_states.[N].sequence_number
    string    Sequence number to be submitted, which is used to record the consumption checkpoint of the stream. Ensure that the sequence number is within the valid range.
  partition_consuming_states.[N].latest_offset
    integer    Latest index position
  partition_consuming_states.[N].earliest_offset
    integer    Earliest index position
  partition_consuming_states.[N].checkpoint_type
    string    Type of the checkpoint.
    
    - **LAST_READ**: Only sequence numbers are recorded in databases.
  partition_consuming_states.[N].status
    string    Current status of the partition
    
    - **CREATING**
    - **ACTIVE**
    - **DELETED**
    - **EXPIRED**
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "app_name": "4aSiZ",
  "has_more": false,
  "partition_consuming_states": [
    {
      "checkpoint_type": "LAST_READ",
      "earliest_offset": 1653120573,
      "latest_offset": 1658297359,
      "partition_id": 0,
      "sequence_number": -1,
      "status": "ACTIVE"
    }
  ],
  "stream_name": "disMonitorTest"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
