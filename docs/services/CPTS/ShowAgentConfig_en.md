# ShowAgentConfig

This API is used for probes to obtain the configuration information during a full-link pressure test.

- Service: CPTS (CPTS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/stress/agents`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --address
    required    string    body    Private IP address of the probe.
  --app_id
    required    integer    body    Application ID.
  --version
    required    string    body    Probe version.
  --agent_id
    optional    string    body    (Optional) Probe ID. Leave blank to register probe. Fill in to update probe configuration.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CPTS ShowAgentConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPTS ShowAgentConfig --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "address": "192.168.1.1",
    "agent_id": 106,
    "app_id": 3,
    "version": "0.3.2"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CPTS ShowAgentConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
  result.agent_id
    integer    Probe ID.
  result.app_log_level
    string    Application log level. The value can be ALL, TRACE, DEBUG, INFO, WARN, ERROR, or OFF.
  result.app_log_path
    string    Application log path.
  result.db_enable
    boolean    Whether the shadow database rule is enabled.
  result.db_shadow_repository
    string    Shadow database name.
  result.db_shadow_type
    string    Shadow database type.
  result.kafka_enable
    boolean    Kafka shadow rule toggle.
  result.kafka_shadow_topic_prefix
    string    Kafka shadow topic prefix.
  result.log_level
    string    Log level. Options: INFO, DEBUG, WARN, and ERROR.
  result.log_path
    string    Log path.
  result.main_switch
    boolean    Shadow rule toggle.
  result.mock_rule_list
    array    Mock rules.
  result.mock_rule_list.enable
    boolean    Whether to enable this function.
  result.mock_rule_list.id
    integer    Rule ID.
  result.mock_rule_list.mock_strategy
    string    Mock policy (Currently, only redirect is supported.)
  result.mock_rule_list.name
    string    Rule name.
  result.mock_rule_list.project_id
    string    Project ID.
  result.mock_rule_list.redirect_url
    string    Redirection.
  result.mock_rule_list.request_method
    string    Request method. Options: GET, POST, PUT, DELET, and PATCH.
  result.mock_rule_list.request_url
    string    Request URL.
  result.mock_rule_list.service_type
    string    Service type. Currently, only HTTP is supported.
  result.redis_enable
    boolean    Whether the shadow Redis rule is enabled.
  result.redis_shadow_key_prefix
    string    Key prefix of the shadow Redis.
  result.redis_shadow_repository
    string    Shadow Redis name.
  result.redis_shadow_type
    string    Shadow Redis type.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "string",
  "extend": {},
  "message": "string",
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
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
