# UpdateAutoScalingPolicy

Update the automatic scaling policy.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/services/{{service_id}}/models/{{model_id}}/auto-scaling-policies/{{policy_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --model_id
    required    string    path    Model ID.
  --policy_id
    required    string    path    Indicates the ID of the automatic scaling policy.
  --service_id
    required    string    path    Service ID.
  --rules.[N].disable
    optional    boolean    body    Indicates whether a rule is disabled. The options are as follows:
    - true: The rule is disabled.
    - false: The rule is enabled.
  --rules.[N].rule_name
    optional    string    body    Specifies the name of an automatic scaling rule. A string of 1 to 20 characters, consisting of only lowercase letters, digits, hyphens (-), and periods (.), and must start and end with a letter or digit.
  --rules.[N].schedule
    optional    string    body    Task execution time and period in a scheduled automatic scaling policy. The format is a CRON expression that contains five fields. The five fields represent minute, hour, date, month, and week. For a week, 0 indicates Sunday, and 1 to 6 indicate Monday to Saturday.
  --rules.[N].target_replicas
    optional    integer    body    Specifies the number of instances to be automatically scaled in or out.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts UpdateAutoScalingPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts UpdateAutoScalingPolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "rules": [
      {
        "disable": false,
        "rule_name": "autoscalingrule001",
        "schedule": "0 0 * * *",
        "target_replicas": 2
      }
    ]
  },
  "path": {
    "model_id": "value",
    "policy_id": "value",
    "project_id": "value",
    "service_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts UpdateAutoScalingPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  policy_id
    string    Specifies the ID of an automatic scaling policy.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "policy_id": "a9c8efe54f584caaa087725895a746b5"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
