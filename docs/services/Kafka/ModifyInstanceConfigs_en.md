# ModifyInstanceConfigs

This API is used to modify instance configurations.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/instances/{{instance_id}}/configs`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --kafka_configs.[N].name
    optional    string    body    Names of configurations to be modified.
  --kafka_configs.[N].value
    optional    string    body    New value of the modified configuration.
```

## Examples

```bash
hcloud Kafka ModifyInstanceConfigs --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Configuration modification task ID.
  dynamic_config
    integer    Number of dynamic configuration parameters to be modified.
  static_config
    integer    Number of static configuration parameters to be modified.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "dynamic_config": 0,
  "job_id": "8abfa7b38ba79a20018ba9afc550576a",
  "static_config": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
