# UpdateAgentHealthStatus

This API is used for probes to report the health status during a full-link pressure test.

- Service: CPTS (CPTS)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/stress/agents/{{agent_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --agent_id
    required    integer    path    Probe ID.
  --update_time
    required    integer    body    The update timestamp (in millisecond) when the probe last obtained the full-link application.
```

## Examples

```bash
hcloud CPTS UpdateAgentHealthStatus --cli-profile=profileName --project_id=value --agent_id=1 --update_time=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    Status code.
  extend
    object    Extended information.
  message
    string    Response.
  result
    string    Result.
  result.id
    integer    Full-link application ID.
  result.result
    string    Probe configuration.
  result.result.agent_id
    integer    Probe ID.
  result.result.app_log_level
    string    Application log level. The value can be ALL, TRACE, DEBUG, INFO, WARN, ERROR, or OFF.
  result.result.app_log_path
    string    Application log path.
  result.result.db_enable
    boolean    Whether the shadow database rule is enabled.
  result.result.db_shadow_repository
    string    Shadow database name.
  result.result.db_shadow_type
    string    Shadow database type.
  result.result.kafka_enable
    boolean    Kafka shadow rule toggle.
  result.result.kafka_shadow_topic_prefix
    string    Kafka shadow topic prefix.
  result.result.log_level
    string    Log level. Options: INFO, DEBUG, WARN, and ERROR.
  result.result.log_path
    string    Log path.
  result.result.main_switch
    boolean    Shadow rule toggle.
  result.result.mock_rule_list
    array    Mock rules.
  result.result.mock_rule_list.enable
    boolean    Whether to enable this function.
  result.result.mock_rule_list.id
    integer    Rule ID.
  result.result.mock_rule_list.mock_strategy
    string    Mock policy (Currently, only redirect is supported.)
  result.result.mock_rule_list.name
    string    Rule name.
  result.result.mock_rule_list.project_id
    string    Project ID.
  result.result.mock_rule_list.redirect_url
    string    Redirection.
  result.result.mock_rule_list.request_method
    string    Request method. Options: GET, POST, PUT, DELET, and PATCH.
  result.result.mock_rule_list.request_url
    string    Request URL.
  result.result.mock_rule_list.service_type
    string    Service type. Currently, only HTTP is supported.
  result.result.redis_enable
    boolean    Whether the shadow Redis rule is enabled.
  result.result.redis_shadow_key_prefix
    string    Key prefix of the shadow Redis.
  result.result.redis_shadow_repository
    string    Shadow Redis name.
  result.result.redis_shadow_type
    string    Shadow Redis type.
  result.status
    string    Full-link application status. Options: CREATING, FAILED, NORMAL, or DELETE.
  result.update_time
    integer    Full-link application update time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "string",
  "extend": {},
  "message": "string",
  "result": {
    "id": 0,
    "result": {
      "agent_id": 0,
      "app_log_level": "string",
      "app_log_path": "string",
      "db_enable": false,
      "db_shadow_repository": "",
      "db_shadow_type": "",
      "kafka_enable": true,
      "kafka_shadow_topic_prefix": "string",
      "log_level": "INFO",
      "log_path": "/opt/cloud/logs/",
      "main_switch": false,
      "mock_rule_list": [
        {
          "enable": true,
          "id": 1,
          "mock_strategy": "redirect",
          "name": "test",
          "project_id": "d61111bc87a5429283677286922222",
          "redirect_url": "https://cde.com",
          "request_method": "GET",
          "request_url": "https://abc.com",
          "service_type": "http"
        }
      ],
      "redis_enable": false,
      "redis_shadow_key_prefix": "",
      "redis_shadow_repository": "",
      "redis_shadow_type": ""
    },
    "status": "string",
    "update_time": 0
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
