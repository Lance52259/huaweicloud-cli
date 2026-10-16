# ChangeAgentStatus

This API is used to enable or disable collection for a specified instance.

- Service: APM (APM)
- API Version: v1
- Request: `POST /v1/apm2/openapi/apm-service/agent-mgr/change-status`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --x-business-id
    required    integer    header    Application ID.
  --instance_list.[N]
    required    array<integer>    body    List of Agent IDs.
  --region
    required    string    body    Region where the Agent is located.
  --target_status
    required    integer    body    Expected Agent status. Options: 0: enabled. 1: disabled.
  --env_id
    optional    integer    body    ID of the environment to which the Agent belongs.
```

## Examples

1. Run `hcloud APM ChangeAgentStatus --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APM ChangeAgentStatus --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "env_id": 1,
    "instance_list": [
      {}
    ],
    "region": "value",
    "target_status": 1
  }
}
```

```bash
hcloud APM ChangeAgentStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "agent_excess": false,
  "flag": "ok"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
