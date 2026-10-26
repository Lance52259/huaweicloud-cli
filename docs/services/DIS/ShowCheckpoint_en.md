# ShowCheckpoint

This API is used to query checkpoint details.

- Service: DIS (DIS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/checkpoints`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app_name
    required    string    query    Name of the app associated with the checkpoint
  --checkpoint_type
    required    string    query    Type of the checkpoint.
    
    - **LAST_READ**: Only sequence numbers are recorded in databases.
  --partition_id
    required    string    query    Identifier of the stream partition to which the checkpoint belongs.Two partition ID formats are available:- shardId-0000000000- 0For example, if a stream has three partitions, the partition IDs are **0**, **1**, and **2**, or **shardId-0000000000**, **shardId-0000000001**, and **shardId-0000000002**.
  --stream_name
    required    string    query    Name of the stream to which the checkpoint belongs
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DIS ShowCheckpoint --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DIS ShowCheckpoint --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app_name": "value",
    "checkpoint_type": "value",
    "partition_id": "value",
    "stream_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DIS ShowCheckpoint --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  sequence_number
    string    Sequence number used to record the consumption checkpoint of the stream
  metadata
    string    Metadata information of the consumer application
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "metadata": "",
  "sequence_number": "newstram"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
