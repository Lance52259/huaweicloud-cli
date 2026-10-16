# UpdateApplicationInstanceResponseSchemaConfiguration

This API is used to update schema attribute mapping configurations of an application to support Subject attribute mapping and the Subject NameID format in SAML assertions. This API can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: IdentityCenter (IdentityCenter)
- API Version: v1
- Request: `PUT /v1/instances/{{instance_id}}/application-instances/{{application_instance_id}}/response-schema-configuration`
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
  --response_schema_config.subject.include
    required    string    body    Included or not.
  --response_schema_config.subject.name_id_format
    required    string    body    NameID format.
  --response_schema_config.properties.{*}.attr_name_format
    optional    string    body    Additional attribute format.
  --response_schema_config.properties.{*}.include
    optional    string    body    Included or not.
  --response_schema_config.supported_name_id_formats.[N]
    optional    array<string>    body    Subject NameID format supported by an application.
```

## Examples

1. Run `hcloud IdentityCenter UpdateApplicationInstanceResponseSchemaConfiguration --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IdentityCenter UpdateApplicationInstanceResponseSchemaConfiguration --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "response_schema_config": {
      "properties": {
        "{*}": {
          "attr_name_format": "value",
          "include": "value"
        }
      },
      "subject": {
        "include": "value",
        "name_id_format": "value"
      },
      "supported_name_id_formats": [
        {}
      ]
    }
  },
  "path": {
    "application_instance_id": "value",
    "instance_id": "value"
  }
}
```

```bash
hcloud IdentityCenter UpdateApplicationInstanceResponseSchemaConfiguration --cli-profile=profileName --cli-jsonInput=request.json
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
