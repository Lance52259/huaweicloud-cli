# ShowTemplateDeployParams

This API is used to query the parameters for deploying templates.

- Service: RGC (RGC)
- API Version: v1
- Request: `GET /v1/rgc/templates/{{template_name}}/deploy-params`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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
