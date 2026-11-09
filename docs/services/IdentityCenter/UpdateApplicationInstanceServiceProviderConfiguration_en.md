# UpdateApplicationInstanceServiceProviderConfiguration

This API is used to update service provider configurations for an application instance. This API can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: IdentityCenter (IdentityCenter)
- API Version: v1
- Request: `PUT /v1/instances/{{instance_id}}/application-instances/{{application_instance_id}}/service-provider-configuration`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Security-Token
    optional    string    header    Security token (session token) of your temporary security credentials. If a temporary security credential is used, this header is required.
  --application_instance_id
    required    string    path    Application instance ID. Its prefix is **app-ins-**.
  --instance_id
    required    string    path    Globally unique ID of an IAM Identity Center instance.
  --service_provider_config
    required    string    body    Service provider configuration.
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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IdentityCenter UpdateApplicationInstanceServiceProviderConfiguration --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IdentityCenter UpdateApplicationInstanceServiceProviderConfiguration --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "service_provider_config": {
      "audience": "string",
      "consumers": [
        {
          "binding": "string",
          "default_value": true,
          "location": "string"
        }
      ],
      "require_request_signature": true,
      "start_url": "string"
    }
  },
  "path": {
    "application_instance_id": "value",
    "instance_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IdentityCenter UpdateApplicationInstanceServiceProviderConfiguration --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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
