# UpdatePlugins

This API is used to enable or disable a plug-in.

- Service: RabbitMQ (RabbitMQ)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/instances/{{instance_id}}/rabbitmq/plugins`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --enable
    optional    boolean    body    Whether to enable the plug-in.
  --plugins
    optional    string    body    Plug-ins. Separated multiple plug-ins with commas (,).
```

## Examples

```bash
hcloud RabbitMQ UpdatePlugins --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Background task ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "8abfa7b27437db8f01744ea8ad4f245e"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
