# UpdateApplicationInstanceServiceProviderConfiguration

This API is used to update service provider configurations for an application instance. This API can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: IdentityCenter (IdentityCenter)
- API Version: v1
- Request: `PUT /v1/instances/{{instance_id}}/application-instances/{{application_instance_id}}/service-provider-configuration`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Security-Token
    optional    string    header    Security token (session token) of your temporary security credentials. If a temporary security credential is used, this header is required.
  --application_instance_id
    required    string    path    Application instance ID. Its prefix is **app-ins-**.
  --instance_id
    required    string    path    Globally unique ID of an IAM Identity Center instance.
  --service_provider_config.audience
    required    string    body    SAML audience.
  --service_provider_config.consumers.[N].binding
    required    string    body    SAML transmission protocol.
  --service_provider_config.consumers.[N].default_value
    required    boolean    body    Whether the recipient is the default recipient.
  --service_provider_config.consumers.[N].location
    required    string    body    SAML ACS Url
  --service_provider_config.require_request_signature
    optional    boolean    body    Whether a signature is required.
  --service_provider_config.start_url
    optional    string    body    Application startup URL.
```

## Examples

1. Run `hcloud IdentityCenter UpdateApplicationInstanceServiceProviderConfiguration --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IdentityCenter UpdateApplicationInstanceServiceProviderConfiguration --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "service_provider_config": {
      "audience": "value",
      "consumers": [
        {
          "binding": "value",
          "default_value": true,
          "location": "value"
        }
      ],
      "require_request_signature": true,
      "start_url": "value"
    }
  },
  "path": {
    "application_instance_id": "value",
    "instance_id": "value"
  }
}
```

```bash
hcloud IdentityCenter UpdateApplicationInstanceServiceProviderConfiguration --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
