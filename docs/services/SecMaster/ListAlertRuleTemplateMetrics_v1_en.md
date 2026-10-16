# ListAlertRuleTemplateMetrics

This API is used to querying alert template overview.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/siem/alert-rules/templates/metrics`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    Workspace ID.
```

## Examples

```bash
hcloud SecMaster ListAlertRuleTemplateMetrics/v1 --cli-profile=profileName --project_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  severity.activity
    integer    Number of activities.
  severity.category
    string    Type.
  severity.metric.{*}
    number    Indicator.
  status.activity
    integer    Number of activities.
  status.category
    string    Type.
  status.metric.{*}
    number    Indicator.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "severity": {
    "category": "GROUP_COUNT",
    "metric": {
      "FATAL": 1,
      "HIGH": 30,
      "MEDIUM": 42,
      "TIPS": 1
    }
  },
  "status": {
    "category": "GROUP_COUNT",
    "metric": {
      "ENABLED": 74,
      "activity": 0
    }
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
