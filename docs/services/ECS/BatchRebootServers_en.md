# BatchRebootServers

This API is used to restart ECSs in a batch based on specified ECS IDs. A maximum of 1000 ECSs can be restarted at a time.

- Service: ECS (ECS)
- API Version: v2
- Request: `POST 01 /v1/{{project_id}}/cloudservers/action`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --reboot.servers.[N].id
    required    string    body    ECS Instance ID
  --reboot.type
    required    string    body    Specifies the type of the restart operation.
    
    - SOFT：soft restart
    - HARD：forcible restart (hard restart)
```

## Examples

```bash
hcloud ECS BatchRebootServers --cli-profile=profileName --project_id=value --reboot.servers.[N].id=value --reboot.type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Specifies the ID of an asynchronous request task.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "70a599e0-31e7-49b7-b260-868f441e862b"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
