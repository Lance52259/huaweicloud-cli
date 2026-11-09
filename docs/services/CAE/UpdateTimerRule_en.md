# UpdateTimerRule

Modify a scheduled start/stop rule.

- Service: CAE (CAE)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/cae/timer-rules/{{timer_rule_id}}`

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
  --timer_rule_id
    required    string    path    ID of a scheduled start/stop policy.
  --api_version
    required    string    body    API version. Fixed value: v1.
  --kind
    required    string    body    API type. Fixed value: TimerRule.
  --spec.cron
    required    string    body    Cron expression.
  --spec.effective_policy
    required    string    body    Trigger mode. Options: onetime and periodic.
  --spec.effective_range
    required    string    body    Scope to which a policy applies. Options: component, application, and environment.
  --spec.name
    required    string    body    Name of a scheduled start/stop policy.
  --spec.status
    required    string    body    Policy status. Options: on and off.
  --spec.type
    required    string    body    Policy type. Options: stop and start.
  --spec.apps.[N].app_id
    optional    string    body    Application ID.
  --spec.apps.[N].app_name
    optional    string    body    Application name.
  --spec.components.[N].component_id
    optional    string    body    Component ID.
  --spec.components.[N].component_name
    optional    string    body    Component name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CAE UpdateTimerRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CAE UpdateTimerRule --skeleton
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
    "project_id": "value",
    "timer_rule_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CAE UpdateTimerRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
