# ChangeOpsWindow

This section describes how to modify the time range for starting a task that affects the running of database instances, for example, operating system upgrade and database software upgrade.

- Service: DDS (DDS)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/maintenance-window`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Specifies the instance ID.
  --end_time
    required    string    body    End time. The value must be in the format of HH:MM and is valid. The current time is the UTC time. It cannot be the same as the start time. It can only be on the hour.
  --start_time
    required    string    body    Start time. The value must be in the format of HH:MM and is valid. The current time is the UTC time. The value cannot be the same as the end time. The value must be on the hour.
```

## Examples

```bash
hcloud DDS ChangeOpsWindow --cli-profile=profileName --project_id=value --instance_id=value --end_time=value --start_time=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
