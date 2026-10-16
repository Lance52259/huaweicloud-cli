# BindAgentPolicy

ID of the policy bound to the agent.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/ai/agent/policy`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --agent_id_list.[N]
    required    array<string>    body    Agent ID
  --group_id
    required    string    body    **Definition**
    Policy group ID.
    **Constraints**
    Mandatory
    **Range**
    The value can contain 1 to 20 characters.
    **Default Value**
    N/A
```

## Examples

1. Run `hcloud HSS BindAgentPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS BindAgentPolicy --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "agent_id_list": [
      {}
    ],
    "group_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud HSS BindAgentPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
