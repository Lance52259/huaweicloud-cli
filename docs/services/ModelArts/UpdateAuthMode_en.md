# UpdateAuthMode

This API is used to modify the authorization mode and permission configuration information of a specified resource or function. This API is used when system administrators can use this API to adjust the access permission of resources. Developers can use this API to update authorization policies to meet new service requirements. Security auditors can use this API to modify authorization configurations to comply with new security specifications. Before using this API, ensure that you have the update permission and the authorization mode of the target resource or function exists. After the API is called, the API updates the authorization mode of the target resource and returns the updated authorization mode information. If you do not have the permission to access this API or the authorization mode of the target resource does not exist, the API will return an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `PUT /v1/auth-mode`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --mode
    required    string    body    **Definition**: Update mode type.
    **Range**
    - **strict**: strict mode
    - **loose**: non-strict mode
```

## Examples

```bash
hcloud ModelArts UpdateAuthMode --cli-profile=profileName --mode=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  domain_id
    string    **Definition**: Account domain ID.
    **Range**: N/A
  mode
    string    **Definition**: Authorization mode.
    **Range**
    - **strict**: strict mode
    - **loose**: non-strict mode
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "domain_id": "06024304b180d5090fbac00141b6cae0",
  "mode": "strict"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
