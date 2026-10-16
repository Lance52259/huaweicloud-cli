# DeleteCheckpoint

This API is used to delete a checkpoint.

- Service: DIS (DIS)
- API Version: v2
- Request: `DELETE /v2/{{project_id}}/checkpoints`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app_name
    required    string    query    Name of the application associated with the checkpoint.
  --checkpoint_type
    required    string    query    Type of the checkpoint.
    
    - **LAST_READ**: Only sequence numbers are recorded in databases.
  --stream_name
    required    string    query    Name of the stream to which the checkpoint belongs
  --partition_id
    optional    string    query    Identifier of the stream partition to which the checkpoint belongs.Two partition ID formats are available:- shardId-0000000000- 0For example, if a stream has three partitions, the partition IDs are **0**, **1**, and **2**, or **shardId-0000000000**, **shardId-0000000001**, and **shardId-0000000002**.
```

## Examples

1. Run `hcloud DIS DeleteCheckpoint --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DIS DeleteCheckpoint --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud DIS DeleteCheckpoint --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
