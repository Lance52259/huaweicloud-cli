# Action

Perform operations on the ECS console, such as starting, stopping, restarting, forcibly restarting, forcibly stopping, and hibernating an ECS.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/orchestration/v3.0/fcecs/servers/action`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Language
    optional    string    header    Indicates a language information.
  --cloud_infra_id
    required    string    body    Indicates the cloud resource pool ID.
  --type
    required    string    body    Power supply operation types:starting ("start"), stopping ("stop"), restarting ("reboot"), and hibernating ("hibernate").
  --vmIds.[N]
    required    array<string>    body    ECS ID List.
  --mode
    optional    string    body    This parameter is mandatory if the value of type is stop or reboot. Value safe indicates a safe mode. Value force indicates a forcible mode.
```

## Examples

1. Run `hcloud ManageOneSCHCS Action --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS Action --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "cloud_infra_id": "value",
    "mode": "value",
    "type": "value",
    "vmIds": [
      {}
    ]
  }
}
```

```bash
hcloud ManageOneSCHCS Action --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_id": "123"
}
```

## Common Error Codes

No built-in error code data for this service.
