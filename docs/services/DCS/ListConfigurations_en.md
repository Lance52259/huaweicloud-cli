# ListConfigurations

This API is used to query the configuration parameters of a DCS instance.

- Service: DCS (DCS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/configs`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
```

## Examples

```bash
hcloud DCS ListConfigurations --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  config_time
    string    Time when the instance was operated on. Format: 2017-03-31T12:24:46.297Z
  instance_id
    string    Instance ID.
  redis_config.[N].param_value
    string    Configuration parameter value.
  redis_config.[N].value_type
    string    Type of the configuration parameter value.
  redis_config.[N].value_range
    string    Range of the configuration parameter value.
  redis_config.[N].description
    string    Description of the configuration item.
  redis_config.[N].default_value
    string    Default value of the configuration parameter.
  redis_config.[N].param_name
    string    Configuration parameter name.
  redis_config.[N].param_id
    string    Configuration parameter ID.
  config_status
    string    Instance modification status.
     - **UPDATING**
     - **FAILURE**
     - **SUCCESS**
  status
    string    Instance status.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "config_status": "SUCCESS",
  "config_time": "2020-07-06T07:04:31.464Z",
  "instance_id": "50829e5a-a4fc-4c01-8651-80be8a491602",
  "redis_config": {
    "default_value": "0",
    "description": "Close the connection after a client is idle for N seconds (0 to disable)",
    "param_id": "1",
    "param_name": "timeout",
    "param_value": "101",
    "value_range": "0-7200",
    "value_type": "Interger"
  },
  "status": "RUNNING"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
