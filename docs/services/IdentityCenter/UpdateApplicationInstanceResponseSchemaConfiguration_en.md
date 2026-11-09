# UpdateApplicationInstanceResponseSchemaConfiguration

This API is used to update schema attribute mapping configurations of an application to support Subject attribute mapping and the Subject NameID format in SAML assertions. This API can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: IdentityCenter (IdentityCenter)
- API Version: v1
- Request: `PUT /v1/instances/{{instance_id}}/application-instances/{{application_instance_id}}/response-schema-configuration`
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
  --response_schema_config
    required    string    body    Configuration for application schema attribute mapping.
  --response_schema_config.subject
    required    string    body    Schema configuration for subject attribute mapping.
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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IdentityCenter UpdateApplicationInstanceResponseSchemaConfiguration --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IdentityCenter UpdateApplicationInstanceResponseSchemaConfiguration --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "response_schema_config": {
      "properties": {
        "{*}": {
          "attr_name_format": "string",
          "include": "YES"
        }
      },
      "subject": {
        "include": "REQUIRED",
        "name_id_format": "string"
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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IdentityCenter UpdateApplicationInstanceResponseSchemaConfiguration --cli-profile=profileName --cli-jsonInput=request.json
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
