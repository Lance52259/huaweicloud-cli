# RunRecord

This API is used to control the recording of a single stream in real time.

- Service: Live (Live)
- API Version: v1
- Request: `POST /v1/{{project_id}}/record/control`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --action
    required    string    query    Operation.Possible values are:- START: Starts recording a pushed stream. If stream interruption occurs and the interruption duration exceeds the threshold, the recording is stopped and will not be automatically started after stream push resumes.- STOP: Stops recording of a specific stream.
  --app
    required    string    body    Application name.
  --publish_domain
    required    string    body    Ingest domain name.
  --stream
    required    string    body    Name of the stream whose recording is to be started or stopped.
```

## Examples

1. Run `hcloud Live RunRecord/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live RunRecord/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "app": "value",
    "publish_domain": "value",
    "stream": "value"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "action": "value"
  }
}
```

```bash
hcloud Live RunRecord/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Request Illegal"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
