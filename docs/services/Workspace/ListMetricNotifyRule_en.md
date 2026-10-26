# ListMetricNotifyRule

Queries notification rules of the corresponding metric.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/statistics/notify-rules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ListMetricNotifyRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListMetricNotifyRule --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ListMetricNotifyRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
