# ListPredefinedTemplates

This API is used to query a list of predefined templates.

- Service: RGC (RGC)
- API Version: v1
- Request: `GET /v1/rgc/predefined-templates`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
```

## Examples

```bash
hcloud RGC ListPredefinedTemplates --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  templates.[N].template_name
    string    Template name.
  templates.[N].template_description
    string    Template description.
  templates.[N].template_category
    string    Template type.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "templates": [
    {
      "template_category": "string",
      "template_description": "string",
      "template_name": "string"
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
