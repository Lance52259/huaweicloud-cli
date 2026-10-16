# ListUserEventsLtsConfigurations

Queries the LTS configuration of user events.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/user-events/lts-configurations`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud Workspace ListUserEventsLtsConfigurations --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  enable
    boolean    Whether to enable LTS log streams.
  log_group_id
    string    Log group ID.
  log_stream_id
    string    Log stream ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "enable": true,
  "log_group_id": "e56e2131-8fa5-42dc-8f26-17b18fd3ec9e",
  "log_stream_id": "049a351d-5164-4bb2-af41-b7e3f3437c80"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
