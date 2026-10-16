# CommitCheckpoint

This API is used to submit checkpoints.

- Service: DIS (DIS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/checkpoints`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app_name
    required    string    body    Name of the app, which is the unique identifier of a user data consumption program.
  --checkpoint_type
    required    string    body    Type of the checkpoint.
    
    - **LAST_READ**: Only sequence numbers are recorded in databases.
  --partition_id
    required    string    body    Partition identifier of the stream.Two partition ID formats are available:- shardId-0000000000- 0For example, if a stream has three partitions, the partition IDs are **0**, **1**, and **2**, or **shardId-0000000000**, **shardId-0000000001**, and **shardId-0000000002**.
  --sequence_number
    required    string    body    Sequence number to be submitted, which is used to record the consumption checkpoint of the stream. Ensure that the sequence number is within the valid range.
  --stream_name
    required    string    body    Name of the stream
  --metadata
    optional    string    body    Metadata information of the consumer application.
    
    The metadata information can contain a maximum of 1,000 characters.
```

## Examples

1. Run `hcloud DIS CommitCheckpoint --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DIS CommitCheckpoint --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "app_name": "value",
    "checkpoint_type": "value",
    "metadata": "value",
    "partition_id": "value",
    "sequence_number": "value",
    "stream_name": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DIS CommitCheckpoint --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
