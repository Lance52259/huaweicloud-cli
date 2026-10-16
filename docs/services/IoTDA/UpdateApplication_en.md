# UpdateApplication

This API is used by an application to update the name of a resource space.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `PUT /v5/iot/{{project_id}}/apps/{{app_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Instance-Id
    optional    string    header    **Parameter description**: instance ID. This parameter is required only when the API is called from the management plane in the physical multi-tenant scenario.
  --app_id
    required    string    path    **Parameter description**: resource space ID, which uniquely identifies a resource space and is allocated by the platform during resource space creation. The resource space corresponds to the original application of the platform. The meaning of the resource space in the platform is the same as that of the application. The only difference lies in the name.
    **Value**: The value can contain a maximum of 36 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --app_name
    optional    string    body    **Parameter description**: resource space name.
    **Value**: The value can contain a maximum of 64 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
```

## Examples

```bash
hcloud IoTDA UpdateApplication --cli-profile=profileName --project_id=value --app_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  app_id
    string    Resource space ID, which uniquely identifies a resource space and is allocated by the platform during resource space creation. The resource space corresponds to the original application of the platform. The meaning of the resource space in the platform is the same as that of the application. The only difference lies in the name.
  app_name
    string    Resource space name.
  create_time
    string    Time when the resource space was created. The value is in the format of yyyyMMdd'T'HHmmss'Z', for example, **20151212T121212Z**.
  default_app
    boolean    Whether the resource space is the default resource space.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "app_id": "0ab87ceecbfc49acbcc8d5acdef3c68c",
  "app_name": "testApp",
  "create_time": "20151212T121212Z",
  "default_app": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
