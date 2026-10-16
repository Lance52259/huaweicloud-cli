# CreateLogtank

This API is used to create a log.

- Service: GA (GA)
- API Version: v1
- Request: `POST /v1/logtanks`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --logtank.log_group_id
    required    string    body    Specifies the log group ID.
  --logtank.log_stream_id
    required    string    body    Specifies the log stream ID.
  --logtank.resource_id
    required    string    body    Specifies the ID of the resource for which LTS is enabled.
  --logtank.resource_type
    required    string    body    The type of the resource interconnected with LTS.
    Range:
    **LISTENER**: Listeners
```

## Examples

1. Run `hcloud GA CreateLogtank --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GA CreateLogtank --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "logtank": {
      "log_group_id": "value",
      "log_stream_id": "value",
      "resource_id": "value",
      "resource_type": "value"
    }
  }
}
```

```bash
hcloud GA CreateLogtank --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "logtank": {
    "created_at": "2019-01-08T01:21:37Z",
    "domain_id": "99a3fff0d03c428eac3678da6a7d0f24",
    "id": "ac1bf54f-6a23-4074-af77-800648d25bc8",
    "log_group_id": "0b43cca4-a11a-4444-8ac5-2feee53a48ab",
    "log_stream_id": "43afe287-2a2d-4bf2-a67d-8a027b9ed80c",
    "project_id": "644056c6947343d498427218e271b545",
    "resource_id": "78d425da-4d5f-422f-b13b-40aa3f49bc55",
    "resource_type": "LISTENER",
    "status": "ACTIVE",
    "updated_at": "2019-01-08T01:21:37Z"
  },
  "request_id": "ac1bf54f-6a23-4074-af77-800648d25bc8"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
