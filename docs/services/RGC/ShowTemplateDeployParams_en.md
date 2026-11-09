# ShowTemplateDeployParams

This API is used to query the parameters for deploying templates.

- Service: RGC (RGC)
- API Version: v1
- Request: `GET /v1/rgc/templates/{{template_name}}/deploy-params`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --template_name
    required    string    path    Template name.
  --version
    required    string    query    Template version.
  --account_id
    optional    string    query    ID of an enrolled account.
```

## Examples

```bash
hcloud RGC ShowTemplateDeployParams --cli-profile=profileName --template_name=value --version=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  variables.[N].default
    object    Default value of a variable.
  variables.[N].name
    string    Variable name.
  variables.[N].description
    string    Variable description.
  variables.[N].nullable
    boolean    Whether the variable can be null.
  variables.[N].sensitive
    boolean    Whether the variable is a sensitive variable.
  variables.[N].type
    string    Variable type.
  variables.[N].validations.[N].condition
    string    Validation conditions.
  variables.[N].validations.[N].error_message
    string    Error message of a validation failure.
  variables.[N].latest_param
    string    Latest deployment parameters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "variables": [
    {
      "default": "object",
      "description": "string",
      "name": "string",
      "nullable": "boolean",
      "sensitive": "boolean",
      "type": "string",
      "validations": [
        {
          "condition": "string",
          "error_message": "string"
        }
      ]
    }
  ]
}
```
### Error response example (HTTP 403)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
