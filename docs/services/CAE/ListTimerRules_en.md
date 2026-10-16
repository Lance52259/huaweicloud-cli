# ListTimerRules

Obtain the scheduled start/stop policy list.

- Service: CAE (CAE)
- API Version: v1
- Request: `GET /v1/{{project_id}}/cae/timer-rules`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
```

## Examples

```bash
hcloud CAE ListTimerRules --cli-profile=profileName --project_id=value --X-Environment-ID=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
"{\n  \"api_version\": \"v1\",\n  \"kind\": \"TimerRule\",\n  \"items\": [\n    {\n      \"id\": \"string\",\n      \"name\": \"string\",\n      \"type\": \"start\",\n      \"env_id\": \"string\",\n      \"cron\": \"0 16 17 31 1 ? 2023\",\n      \"component_number\": 2,\n      \"status\": \"off\",\n      \"last_execution_status\": \"normal\",\n      \"effective_range\": \"application\",\n      \"effective_policy\": \"onetime\",\n      \"apps\": [\n        {\n          \"app_id\": \"string\",\n          \"app_name\": \"string\"\n        }\n      ]\n    },\n    {\n      \"id\": \"string\",\n      \"name\": \"string\",\n      \"type\": \"start\",\n      \"env_id\": \"string\",\n      \"cron\": \"0 48 17 ? * * *\",\n      \"component_number\": 2,\n      \"status\": \"on\",\n      \"last_execution_status\": \"abnormal\",\n      \"effective_range\": \"environment\",\n      \"effective_policy\": \"periodic\"\n    },\n    {\n      \"id\": \"string\",\n      \"name\": \"string\",\n      \"type\": \"stop\",\n      \"env_id\": \"string\",\n      \"cron\": \"0 16 17 31 1 ? 2023\",\n      \"component_number\": 2,\n      \"status\": \"off\",\n      \"last_execution_status\": \"executing\",\n      \"effective_range\": \"component\",\n      \"effective_policy\": \"onetime\",\n      \"components\": [\n        { \n          \"component_id\": \"string\", \n          \"component_name\": \"string\"\n        }\n      ]\n    }\n  ]\n}"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
