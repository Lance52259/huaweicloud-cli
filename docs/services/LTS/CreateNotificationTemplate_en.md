# CreateNotificationTemplate

This interface is used to create notification templates. Currently, a maximum of 100 notification templates can be created for each account. The name cannot be changed after being created.

- Service: LTS (LTS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/{{domain_id}}/lts/events/notification/templates`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --domain_id
    required    string    path    Tenant ID. For details, see Obtaining Account IDs, Project IDs, Log Group IDs, and Log Stream IDs.（https://support.huaweicloud.com/api-lts/lts_api_0006.html）。
  --locale
    required    string    body    Language, which is mandatory. Currently, the value can be zh-cn or en-us.
  --name
    required    string    body    Notification rule name, which is mandatory. It contains only Chinese characters, digits, letters, underscores (_), and hyphens (-). It cannot start or end with special characters such as underscores (_). It is a string of 1 to 100 characters and cannot be modified after being created.
  --source
    required    string    body    Template source. Currently, this parameter is mandatory to LTS. Otherwise, the template cannot be filtered out.
  --templates.[N].content
    required    string    body    In the sub-template body, only the following variables are supported for the variables following the $ symbol. The supported variables vary according to the alarm type (keyword alarm and SQL alarm).
    Currently, the two types of alarms have the following common variables: Alarm severity: ${event_severity}; Occurrence time: ${starts_at}; Alarm source: $event.metadata.resource_provider; Resource type: $event.metadata.resource_type; Resource ID: ${resources}; Statistics Type: Keyword Statistics; Expression: $event.annotations.condition_expression; current value: $event.annotations.current_value ; Statistical period: $event.annotations.frequency;
    Keywords: alarm specific variable: query time: $event.annotations.results[0].time; Run the $event.annotations.results[0].raw_results command to query logs.
    SQL alarm-specific variable: log group/stream name: $event.annotations.results[0].resource_id; Query statement: $event.annotations.results[0].sql; Query time: $event.annotations.results[0].time; Query URL: $event.annotations.results[0].url; Run the $event.annotations.results[0].raw_results command to query logs.
    semicolon after variable"; "is an English symbol and must be added. Otherwise, the template will fail to be replaced.
  --templates.[N].sub_type
    required    string    body    Template subtype. Only the following five types are supported: sms,dingding,wechat,webhook,email.
  --desc
    optional    string    body    Template description, which is mandatory. The value can contain only Chinese characters, digits, letters, and underscores (_). The value cannot start or end with an underscore (_). The value is a string of 0 to 1024 characters.
  --templates.[N].topic
    optional    string    body    Email subject. This parameter is valid only when sub_type is set to email.
  --type.[N]
    optional    array<string>    body    Reserved field. This field is optional. Only SMS, DingTalk, wechat, email, and webhook are supported.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud LTS CreateNotificationTemplate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud LTS CreateNotificationTemplate --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "desc": "It's a description",
    "locale": "zh-cn",
    "name": "keywords_template",
    "source": "LTS",
    "templates": [
      {
        "content": "Alarm severity: ${event_severity};\nOccurrence time: ${starts_at};\nAlarm source: $event.metadata.resource_provider;\nResource type: $event.metadata.resource_type;\nResource ID: ${resources};\nStatistics Type: Keyword Statistics;\nexpression: $event.annotations.condition_expression;\ncurrent value: $event.annotations.current_value;\nStatistical period: $event.annotations.frequency;\nQuery time: $event.annotations.results[0].time;\nRun the $event.annotations.results[0].raw_results command to query logs.",
        "sub_type": "email",
        "topic": "value"
      }
    ],
    "type": [
      {}
    ]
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
hcloud LTS CreateNotificationTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  desc
    string    -
  locale
    string    -
  name
    string    -
  source
    string    -
  templates
    array    -
  templates.content
    string    -
  templates.sendType
    string    -
  templates.sub_type
    string    -
  templates.topic
    string    -
  templates.version
    string    -
  type
    array    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "desc": "string",
  "locale": "string",
  "name": "string",
  "source": "string",
  "templates": [
    {
      "content": "string",
      "sendType": "string",
      "sub_type": "string",
      "topic": "string",
      "version": "string"
    }
  ],
  "type": [
    "string"
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "LTS.2014",
  "error_msg": "desc is invalid!"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "LTS.2014",
  "error_msg": "Failed to create notification template."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
