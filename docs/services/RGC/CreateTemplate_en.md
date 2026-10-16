# CreateTemplate

This API is used to create an RFS template.

- Service: RGC (RGC)
- API Version: v1
- Request: `POST /v1/rgc/templates`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --template_name
    required    string    body    Template name.
  --template_type
    required    string    body    Template type, either preset or custom.
  --template_body
    optional    string    body    Template content.
  --template_description
    optional    string    body    Template description.
```

## Examples

1. Run `hcloud RGC CreateTemplate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RGC CreateTemplate --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "template_body": "value",
    "template_description": "value",
    "template_name": "value",
    "template_type": "value"
  }
}
```

```bash
hcloud RGC CreateTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "template_id": "string",
  "template_name": "string",
  "template_version": "string"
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
