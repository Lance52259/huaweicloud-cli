# ListAlertRuleTemplateMetrics

This API is used to query the alert rule template overview.

- Service: SecMaster (SecMaster)
- API Version: v2
- Request: `GET /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/alert-rules/templates/metrics`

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
hcloud SecMaster ListAlertRuleTemplateMetrics/v2 --cli-profile=profileName --project_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  severity.metric.HIGH
    integer    The number of **HIGH** alerts.
  severity.metric.TIPS
    integer    The number of **TIPS** alerts.
  severity.metric.FATAL
    integer    The number of **FATAL** alerts.
  severity.metric.LOW
    integer    The number of **LOW** alerts.
  severity.metric.MEDIUM
    integer    The number of **MEDIUM** alerts.
  severity.category
    string    Classification method.
  status.metric.activity
    integer    The number of active alert rules.
  status.metric.ENABLED
    integer    The number of enabled alert rules.
  status.metric.DISABLED
    integer    The number of disabled alert rules.
  status.category
    string    Classification method.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "severity": {
    "category": "GROUP_COUNT",
    "metric": {
      "FATAL": 1,
      "HIGH": 32,
      "LOW": 1,
      "MEDIUM": 43,
      "TIPS": 1
    }
  },
  "status": {
    "category": "GROUP_COUNT",
    "metric": {
      "ENABLED": 78,
      "activity": 11
    }
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
