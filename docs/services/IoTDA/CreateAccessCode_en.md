# CreateAccessCode

This API is used by a client to generate an access credential, so the client can use the credential to connect to the platform through a protocol such as AMQP. Only one record is retained. If the API is called again, the access credential is reset and the previous one becomes invalid.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `POST /v5/iot/{{project_id}}/auth/accesscode`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Instance-Id
    optional    string    header    **Parameter description**: instance ID. This parameter is required only when the API is called from the management plane in the physical multi-tenant scenario.
  --force_disconnect
    optional    boolean    body    ** Parameter description**: whether to disconnect the AMQP/MQTT connection.
  --type
    optional    string    body    **Parameter description**: access credential type. The default value is **AMQP**.
    **Options**:
    - AMQP
```

## Examples

```bash
hcloud IoTDA CreateAccessCode --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 201) fields:

```text
  access_key
    string    Access credential name, which consists of 8 random characters.
  access_code
    string    Access credential.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "access_code": "examples",
  "access_key": "examples"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
