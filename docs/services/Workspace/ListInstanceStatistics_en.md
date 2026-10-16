# ListInstanceStatistics

Queries the statistics of agent instances, including the total number of desktops, number of desktops without models configured, number of desktops without channels configured, and number of risky desktops.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v3/ai-agents/instances/statistics`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --ai_agent_type
    optional    string    query    Agent type.
```

## Examples

```bash
hcloud Workspace ListInstanceStatistics --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Total number of desktops.
  unconfigured_model_count
    integer    Number of desktops without models configured.
  unconfigured_channel_count
    integer    Number of desktops without channels configured.
  risk_count
    integer    Number of risky desktops.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "risk_count": 5,
  "total_count": 100,
  "unconfigured_channel_count": 15,
  "unconfigured_model_count": 20
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
