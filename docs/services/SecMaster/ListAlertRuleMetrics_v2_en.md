# ListAlertRuleMetrics

This API is used to query alert rule overview.

- Service: SecMaster (SecMaster)
- API Version: v2
- Request: `GET /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/alert-rules/metrics`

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
hcloud SecMaster ListAlertRuleMetrics/v2 --cli-profile=profileName --project_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  cu_usage.usage_category
    string    **Definition**
    Directory.
    - **USAGE**: usage
    
    **Constraints**
    N/A
    **Range**
    - **USAGE**
    
    **Default Value**
    N/A
  cu_usage.usage_metric.used
    string    Used.
  cu_usage.usage_metric.un_used
    string    Not used.
  cu_usage.usage_metric.is_percentage
    boolean    Percentage (%).
  alert_severities.severity_category
    string    **Definition**
    Directory.
    - **SEVERITY**
    
    **Constraints**
    N/A
    **Range**
    - SEVERITY
    
    **Default Value**
    N/A
  alert_severities.metric.key
    string    **Definition**
    Alert severity.
    - **TIPS**: informational
    - **LOW**: low risk
    - **MEDIUM**: medium risk
    - **HIGH**: high risk
    - **FATAL**: critical
    
    **Constraints**
    N/A
    **Range**
    - **TIPS**
    - **LOW**
    - **MEDIUM**
    - **HIGH**
    - **FATAL**
    
    **Default Value**
    N/A
  alert_severities.metric.value
    integer    Value.
  metrics_status.metrics_category
    string    **Definition**
    Directory metrics.
    - **STATUS**
    
    **Constraints**
    N/A
    **Range**
    - STATUS
    
    **Default Value**
    N/A
  metrics_status.status_metric.enabled
    integer    Number of enabled.
  metrics_status.status_metric.disabled
    integer    Number of disabled.
  metrics_status.status_metric.error
    integer    Number of errors.
  metrics_status.status_metric.is_percentage
    boolean    Percentage (%).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "alert_severities": {
    "metric": {
      "key": "FATAL",
      "value": 1
    },
    "severity_category": "SEVERITY"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
