# ListPlugins

This API is used to list plug-ins.

- Service: RabbitMQ (RabbitMQ)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/rabbitmq/plugins`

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
hcloud RabbitMQ ListPlugins --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  plugins_modifying
    boolean    Whether the plug-in is being changed.
  plugins.[N].running
    boolean    Whether the plug-in is running.
  plugins.[N].enable
    boolean    Whether the plug-in is enabled.
  plugins.[N].name
    string    Plug-in name.
  plugins.[N].version
    string    Plug-in version.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "plugins": [
    {
      "enable": true,
      "name": "string",
      "running": true,
      "version": "string"
    }
  ],
  "plugins_modifying": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
