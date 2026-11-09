# ListNotificationTemplate

This interface is used to preview the email format of a notification template.

- Service: LTS (LTS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/{{domain_id}}/lts/events/notification/templates/view`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --domain_id
    required    string    path    Account ID. For details, see Obtaining Account IDs, Project IDs, Log Group IDs, and Log Stream IDs.（https://support.huaweicloud.com/api-lts/lts_api_0006.html）。
  --language
    required    string    body    Language zh-cn Chinese, en-us English
  --source
    required    string    body    Source. The value can only be LTS.
  --templates
    required    string    body    Email Template Content
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud LTS ListNotificationTemplate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud LTS ListNotificationTemplate --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "language": "zh-cn",
    "source": "LTS",
    "templates": "Notification type: ${event_type};\nquantity: ${count};\nEvent level: ${event_severity};\nEvent name: ${event_name};\nOccurrence time: ${starts_at};\nEvent source: ${resource_provider};\nResource type: ${resource_type};\nResource ID: ${resources};\nPossible cause: ${alarm_probableCause_zh};\nAdditional information: ${message};\nSuggestion: ${alarm_fix_suggestion_zh};\nLTS data: $.__results[0].query[0].name;"
  },
  "path": {
    "domain_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud LTS ListNotificationTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  template
    string    It is an HTML text, which needs to be parsed and displayed.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "template": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
