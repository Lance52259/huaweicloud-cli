# UpdateScheduledEvent

update scheduled-event

- Service: ECS (ECS)
- API Version: v2
- Request: `PUT /v3/{{project_id}}/instance-scheduled-events/{{id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    required    string    path    resource id
  --not_before
    required    string    body    The scheduled start time, the new start time must be earlier than not_before_deadline
```

## Examples

```bash
hcloud ECS UpdateScheduledEvent --cli-profile=profileName --project_id=value --id=value --not_before=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
