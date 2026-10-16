# UpdateApplication

This API is used to update a platform application.

- Service: SMN (SMN)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/notifications/applications/{{application_urn}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --application_urn
    required    string    path    Specifies the unique resource identifier of the application. To obtain it, see [Querying an Application](smn_api_57004.xml).
  --platform_credential
    required    string    body    For HMS, set it to the app secret,
    which contains 32 to 64 characters and includes letters and digits only.
    
    For APNS and APNS_SANDBOX, set it to the certificate private key,
    which is encoded using Base64 and cannot exceed 8 KB.
  --platform_principal
    required    string    body    For HMS, set it to the app ID, which contains a maximum of 20 characters, including only letters and digits.
    
    For APNS and APNS_SANDBOX, set it to the platform certificate, which is encoded using Base64 and cannot exceed 8 KB.
```

## Examples

```bash
hcloud SMN UpdateApplication --cli-profile=profileName --project_id=value --application_urn=value --platform_credential=value --platform_principal=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the request ID, which is unique.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "6a63a18b8bab40ffb71ebd9cb80d0085"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
