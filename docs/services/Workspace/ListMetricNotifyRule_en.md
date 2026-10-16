# ListMetricNotifyRule

Queries notification rules of the corresponding metric.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/statistics/notify-rules`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    The number of records for each query ranges from 1 to 100. The default value is **10**.
  --metric_name
    optional    string    query    Metric name (exact match).
  --offset
    optional    integer    query    Query offset. The default value is **0**.
  --rule_id
    optional    string    query    Notification rule ID.
```

## Examples

1. Run `hcloud Workspace ListMetricNotifyRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListMetricNotifyRule --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "metric_name": "value",
    "offset": 1,
    "rule_id": "value"
  }
}
```

```bash
hcloud Workspace ListMetricNotifyRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total number.
  items.[N].rule_id
    string    Rule ID.
  items.[N].metric_name
    string    Metric name. Currently, the value can only be **desktop_idle_duration**, which is fixed.
    * `desktop_idle_duration` - Desktop idle duration
  items.[N].threshold
    integer    Statistical period (days).
  items.[N].comparison_operator
    string    Condition for comparing a metric statistical value with the threshold.
    * `>=` - Triggered when the metric statistical value is greater than or equal to the threshold.
    * `>` - Triggered when the metric statistical value is greater than the threshold.
    * `=` - Triggered when the metric statistical value is equal to the threshold.
    * `<=` - Triggered when the metric statistical value is less than or equal to the threshold.
    * `<` - Triggered when the metric statistical value is less than the threshold.
  items.[N].interval
    integer    Interval for sending the next notification after the notification is triggered. The default value is once a day.
  items.[N].enable
    boolean    Whether to enable or disable a rule. **true**: enable; **false**: disable.
  items.[N].notify_object
    string    Notification object; uniform resource name (URN) of an SMN topic.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 0,
  "items": [
    {
      "comparison_operator": "",
      "enable": true,
      "interval": 1,
      "metric_name": "desktop_idle_duration",
      "notify_object": "urn:smn:REGION_ID:XXX-XXX-XXX:topicName",
      "rule_id": "xxxx-xxxx-xxxx",
      "threshold": 30
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
