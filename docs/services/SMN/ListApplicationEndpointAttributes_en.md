# ListApplicationEndpointAttributes

This API is used to query attributes of an endpoint.

- Service: SMN (SMN)
- API Version: v2
- Request: `GET /v2/{{project_id}}/notifications/endpoints/{{endpoint_urn}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --endpoint_urn
    required    string    path    Specifies the unique resource identifier of the endpoint. To obtain it, see [Querying the Endpoints of an Application](smn_api_58004.xml).
```

## Examples

```bash
hcloud SMN ListApplicationEndpointAttributes --cli-profile=profileName --project_id=value --endpoint_urn=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the request ID, which is unique.
  attributes.enabled
    string    Specifies whether an endpoint is enabled for notifications.
  attributes.token
    string    Specifies the device token.
  attributes.user_data
    string    Specifies the user data.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "attributes": {
    "enabled": "true",
    "token": "3708232124742383445",
    "user_data": "abc"
  },
  "request_id": "c90d871f77f7425cae0a8b772a563d17"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
