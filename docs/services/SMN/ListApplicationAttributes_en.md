# ListApplicationAttributes

This API is used to query attributes of a platform application.

- Service: SMN (SMN)
- API Version: v2
- Request: `GET /v2/{{project_id}}/notifications/applications/{{application_urn}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --application_urn
    required    string    path    Specifies the unique resource identifier of the application. To obtain it, see [Querying an Application](smn_api_57004.xml).
```

## Examples

```bash
hcloud SMN ListApplicationAttributes --cli-profile=profileName --project_id=value --application_urn=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the request ID, which is unique.
  application_id
    string    Specifies the application ID, which is unique.
  attributes.enabled
    string    Specifies whether the platform application is enabled.
  attributes.apple_certificate_expiration_date
    string    Specifies the time when the Apple certificate expires. This parameter is available only for the APNS and APNS_SANDBOX platforms. The value is a UTC time in YYYY-MM-DDTHH:MM:SSZ format.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "application_id": "b1b8643dc12b4g77ad6e35a16003119b",
  "attributes": {
    "apple_certificate_expiration_date": "2018-03-09T12:21:40Z",
    "enabled": "true"
  },
  "request_id": "6a63a18b8bab40ffb71ebd9cb80d0085"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
