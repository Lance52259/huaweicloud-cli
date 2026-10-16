# ListMergeChannelsTask



- Service: MPC (MPC)
- API Version: v1
- Request: `GET /v1/{{project_id}}/audio/services/merge_channels/task`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Project_Id
    optional    string    header    Project ID. This parameter is mandatory when AK/SK-based authentication is used. It is same as the project ID in path parameters.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory when AK/SK-based authentication is used.
  --end_time
    optional    string    query    -
  --page
    optional    integer    query    -
  --size
    optional    integer    query    -
  --start_time
    optional    string    query    -
  --status
    optional    string    query    -
  --task_id
    optional    array<string>    query    -
```

## Examples

1. Run `hcloud MPC ListMergeChannelsTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud MPC ListMergeChannelsTask --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "page": 1,
    "size": 1,
    "start_time": "value",
    "status": "value",
    "task_id": [
      "value1"
    ]
  }
}
```

```bash
hcloud MPC ListMergeChannelsTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  task_array.[N]
    array<string>    -
  is_truncated
    integer    -
  total
    integer    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_truncated": 0,
  "task_array": [
    {
      "audio_files": [
        {
          "input": {
            "bucket": "string",
            "file_name": "string",
            "location": "string",
            "object": "string"
          },
          "tracks_info": [
            {
              "channel_layout": "string",
              "language": "string"
            }
          ]
        }
      ],
      "create_time": "string",
      "description": "string",
      "end_time": "string",
      "output": {
        "bucket": "string",
        "file_name": "string",
        "location": "string",
        "object": "string"
      },
      "output_filename": "string",
      "status": "string",
      "task_id": "string"
    }
  ],
  "total": 0
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
