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

Successful response (HTTP 200) fields:

```text
  id
    string    Specifies the ID of a built-in assignment package template.
  template_key
    string    Specifies the name of a built-in assignment package template.
  description
    string    Specifies the description for a built-in assignment package template.
  template_body
    string    Specifies the content of a built-in assignment package template.
  parameters.{*}.name
    string    Specifies the name of a parameter for a built-in assignment package template.
  parameters.{*}.description
    string    Specifies the description of a parameter for a built-in assignment package template.
  parameters.{*}.default_value
    object    Specifies the default value of a parameter for a built-in assignment package.
  parameters.{*}.allowed_values.[N]
    array<object>    Specifies allowed values of the parameter.
  parameters.{*}.minimum
    number    Specifies the minimum value of the policy parameter.
  parameters.{*}.maximum
    number    Specifies the maximum value of the policy parameter.
  parameters.{*}.min_items
    integer    Specifies the minimum number of the policy parameter.
  parameters.{*}.max_items
    integer    Specifies the maximum number of the policy parameter.
  parameters.{*}.min_length
    integer    Specifies the minimum string length for policy parameters or for each item.
  parameters.{*}.max_length
    integer    Specifies the maximum string length for policy parameters or for each item.
  parameters.{*}.pattern
    string    Specifies the pattern for policy parameters or for each item.
  parameters.{*}.type
    string    Specifies the type of a parameter for a built-in assignment package template.
```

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
