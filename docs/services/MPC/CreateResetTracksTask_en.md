# CreateResetTracksTask



- Service: MPC (MPC)
- API Version: v1
- Request: `POST /v1/{{project_id}}/audio/services/reset_tracks/task`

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
  --audio_file.input.bucket
    optional    string    body    OBS bucket name
  --audio_file.input.file_name
    optional    string    body    Name of an output file.
    
     - If this parameter is specified, the output object name is *object/file_name*.
     - If this parameter is not specified, the output object name is *object/xxx*, where *xxx* is allocated by MPC.
  --audio_file.input.location
    optional    string    body    Region where an OBS bucket is located. It must be the same as the region where MPC is deployed.
  --audio_file.input.object
    optional    string    body    File path.
    
     - If this parameter is used for an input, a specific path must be specified.
     - If this parameter is used for an output, only the directory for storing the outputs needs to be specified.
  --audio_file.output.bucket
    optional    string    body    OBS bucket name
  --audio_file.output.file_name
    optional    string    body    Name of an output file.
    
     - If this parameter is specified, the output object name is *object/file_name*.
     - If this parameter is not specified, the output object name is *object/xxx*, where *xxx* is allocated by MPC.
  --audio_file.output.location
    optional    string    body    Region where an OBS bucket is located. It must be the same as the region where MPC is deployed.
  --audio_file.output.object
    optional    string    body    File path.
    
     - If this parameter is used for an input, a specific path must be specified.
     - If this parameter is used for an output, only the directory for storing the outputs needs to be specified.
  --audio_file.output_filename
    optional    string    body    -
  --audio_file.tracks_info.[N].channel_layout
    optional    string    body    Audio channel layout of the audio track
  --audio_file.tracks_info.[N].language
    optional    string    body    Language description of the audio track
```

## Examples

1. Run `hcloud MPC CreateResetTracksTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud MPC CreateResetTracksTask --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "audio_file": {
      "input": {
        "bucket": "value",
        "file_name": "value",
        "location": "value",
        "object": "value"
      },
      "output": {
        "bucket": "value",
        "file_name": "value",
        "location": "value",
        "object": "value"
      },
      "output_filename": "value",
      "tracks_info": [
        {
          "channel_layout": "value",
          "language": "value"
        }
      ]
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud MPC CreateResetTracksTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  task_id
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_id": "string"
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
