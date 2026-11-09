# CreateTimerRule

This API is used to create a scheduled start/stop policy.

- Service: CAE (CAE)
- API Version: v1
- Request: `POST /v1/{{project_id}}/cae/timer-rules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Environment-ID
    required    string    header    Environment ID.
    - To obtain an environment ID, see [Obtaining the Environment List](ListEnvironments.html) in CAE API Reference.
    - In the response, id under items indicates the environment ID.
  --X-Enterprise-Project-ID
    optional    string    header    Enterprise project ID.
    - When an environment is created, it will be bound with an enterprise project ID.
    - Enter 0 or up to 36 characters in UUID format with hyphens (-).
    - If this parameter is not specified or set to 0, resources in the default enterprise project are queried.
    
    > For details about how to obtain enterprise project IDs and enterprise project features, see [Enterprise Management User Guide](https://support.huaweicloud.com/intl/en-us/usermanual-em/en-us_topic_0126101490.html).
  --api_version
    optional    string    body    API version. Fixed value: v1.
  --kind
    optional    string    body    API type. Fixed value: TimerRule.
  --spec.apps.[N].app_id
    optional    string    body    Application ID.
  --spec.apps.[N].app_name
    optional    string    body    Application name.
  --spec.components.[N].component_id
    optional    string    body    Component ID.
  --spec.components.[N].component_name
    optional    string    body    Component name.
  --spec.cron
    optional    string    body    Cron expression.
  --spec.effective_policy
    optional    string    body    Trigger mode. Options: onetime and periodic.
  --spec.effective_range
    optional    string    body    Scope to which a policy applies. Options: component, application, and environment.
  --spec.name
    optional    string    body    Name of a scheduled start/stop policy.
  --spec.status
    optional    string    body    Policy status. Options: on and off.
  --spec.type
    optional    string    body    Policy type. Options: stop and start.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CAE CreateTimerRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CAE CreateTimerRule --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "api_version": "v1",
    "kind": "TimerRule",
    "spec": {
      "apps": [
        {
          "app_id": "string",
          "app_name": "string"
        }
      ],
      "components": [
        {
          "component_id": "string",
          "component_name": "string"
        }
      ],
      "cron": "string",
      "effective_policy": "string",
      "effective_range": "string",
      "name": "string",
      "status": "string",
      "type": "string"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CAE CreateTimerRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  api_version
    string    API version. Fixed value: v1.
  kind
    string    API type. Fixed value: TimerRule.
  items.[N].id
    string    ID of a scheduled start/stop policy. This parameter is ignored during policy creation.
  items.[N].name
    string    Name of a scheduled start/stop policy.
  items.[N].type
    string    Policy type. Options: stop and start.
  items.[N].status
    string    Policy status. Options: on and off.
  items.[N].env_id
    string    Environment ID.
  items.[N].apps.[N].app_id
    string    Application ID.
  items.[N].apps.[N].app_name
    string    Application name.
  items.[N].components.[N].component_id
    string    Component ID.
  items.[N].components.[N].component_name
    string    Component name.
  items.[N].component_number
    integer    Number of components to which a scheduled start/stop policy applies. This parameter is ignored during policy creation.
  items.[N].cron
    string    Cron expression.
  items.[N].effective_range
    string    Scope to which a policy applies. Options: component, application, and environment.
  items.[N].effective_policy
    string    Trigger mode. Options: onetime and periodic.
  items.[N].last_execution_status
    string    Status of the last execution. Options: abnormal, normal, and executing. This parameter is ignored during policy creation.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"{\n  \"api_version\": \"v1\",\n  \"kind\": \"TimerRule\",\n  \"items\": [\n    {\n      \"id\": \"string\",\n      \"name\": \"string\",\n      \"type\": \"start\",\n      \"env_id\": \"string\",\n      \"cron\": \"0 16 17 31 1 ? 2023\",\n      \"component_number\": 2,\n      \"status\": \"off\",\n      \"last_execution_status\": \"normal\",\n      \"effective_range\": \"application\",\n      \"effective_policy\": \"onetime\",\n      \"apps\": [\n        {\n          \"app_id\": \"string\",\n          \"app_name\": \"string\"\n        }\n      ]\n  ]\n}"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
