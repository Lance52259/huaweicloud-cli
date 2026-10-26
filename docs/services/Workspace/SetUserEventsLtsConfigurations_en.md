# SetUserEventsLtsConfigurations

Configures LTS for user events.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/user-events/lts-configurations`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enable
    required    boolean    body    Whether to enable LTS log streams.
  --log_group_id
    optional    string    body    Log group ID.
  --log_stream_id
    optional    string    body    Log stream ID.
```

## Examples

```bash
hcloud Workspace SetUserEventsLtsConfigurations --cli-profile=profileName --project_id=value --enable=true
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
