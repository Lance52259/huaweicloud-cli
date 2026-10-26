# ShowBuiltInConformancePackTemplate

This API is used to query a built-in assignment package template by ID.

- Service: Config (Config)
- API Version: v1
- Request: `GET /v1/resource-manager/conformance-packs/templates/{{template_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Specifies the language of the information to return. The default value is zh-cn.
  --template_id
    required    string    path    Specifies the ID of an assignment package template.
```

## Examples

```bash
hcloud Config ShowBuiltInConformancePackTemplate --cli-profile=profileName --template_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "description": "Example of a built-in assignment package template",
  "id": "k0123456789",
  "parameters": {
    "listOfAllowedFlavors": {
      "allowed_values": [
        "STAT"
      ],
      "default_value": "STAT",
      "description": "The list of allowed flavor types.",
      "type": "Array"
    }
  },
  "template_body": "Omit it.",
  "template_key": "example-001.yaml"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
