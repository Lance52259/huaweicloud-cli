# AddMetricNotifyRule

Adds notification rules of the corresponding metric. A notification is sent when the rules are met.
The rules of the same metric must be unique.
Metric name. Currently, the value can only be **desktop_idle_duration**, which is fixed.
  * `desktop_idle_duration` - Desktop idle duration. Only '>=' threshold is allowed.
Note: You need to add an agency for the cloud service. Otherwise, notifications cannot be sent to SMN.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/statistics/notify-rules`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --comparison_operator
    required    string    body    Condition for comparing a metric statistical value with the threshold.
    * `>=` - Triggered when the metric statistical value is greater than or equal to the threshold.
    * `>` - Triggered when the metric statistical value is greater than the threshold.
    * `=` - Triggered when the metric statistical value is equal to the threshold.
    * `<=` - Triggered when the metric statistical value is less than or equal to the threshold.
    * `<` - Triggered when the metric statistical value is less than the threshold.
  --enable
    required    boolean    body    Whether to enable or disable a rule. **true**: enable; **false**: disable.
  --metric_name
    required    string    body    Metric name. Currently, the value can only be **desktop_idle_duration**, which is fixed.
    The rules of the same metric must be unique.
    * `desktop_idle_duration` - Desktop idle duration. Only '>=' threshold is allowed.
  --notify_object
    required    string    body    Notification object; uniform resource name (URN) of an SMN topic.
  --interval
    optional    integer    body    Interval for sending the next notification after the notification is triggered. The default value is once a day.
  --threshold
    optional    integer    body    Rule configuration – Threshold (day)
```

## Examples

1. Run `hcloud Workspace AddMetricNotifyRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace AddMetricNotifyRule --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "comparison_operator": "value",
    "enable": true,
    "interval": 1,
    "metric_name": "value",
    "notify_object": "value",
    "threshold": 1
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace AddMetricNotifyRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  rule_id
    string    Rule ID.
  metric_name
    string    Metric name. Currently, the value can only be **desktop_idle_duration**, which is fixed.
    * `desktop_idle_duration` - Desktop idle duration
  threshold
    integer    Statistical period (days).
  comparison_operator
    string    Condition for comparing a metric statistical value with the threshold.
    * `>=` - Triggered when the metric statistical value is greater than or equal to the threshold.
    * `>` - Triggered when the metric statistical value is greater than the threshold.
    * `=` - Triggered when the metric statistical value is equal to the threshold.
    * `<=` - Triggered when the metric statistical value is less than or equal to the threshold.
    * `<` - Triggered when the metric statistical value is less than the threshold.
  interval
    integer    Interval for sending the next notification after the notification is triggered. The default value is once a day.
  enable
    boolean    Whether to enable or disable a rule. **true**: enable; **false**: disable.
  notify_object
    string    Notification object; uniform resource name (URN) of an SMN topic.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "comparison_operator": "",
  "enable": true,
  "interval": 1,
  "metric_name": "desktop_idle_duration",
  "notify_object": "urn:smn:REGION_ID:XXX-XXX-XXX:topicName",
  "rule_id": "xxxx-xxxx-xxxx",
  "threshold": 30
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
