# ListBuiltInConformancePackTemplates

This API is used to query built-in assignment package templates.

- Service: Config (Config)
- API Version: v1
- Request: `GET /v1/resource-manager/conformance-packs/templates`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Language
    optional    string    header    Specifies the language of the information to return. The default value is zh-cn.
  --limit
    optional    integer    query    Specifies the maximum number of records to return.
  --marker
    optional    string    query    Specifies the pagination parameter. You can use the marker value returned in the previous request as the number of the first page of records to return in this request.
  --template_key
    optional    string    query    Specifies the name of a built-in assignment package template.
```

## Examples

1. Run `hcloud Config ListBuiltInConformancePackTemplates --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Config ListBuiltInConformancePackTemplates --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "limit": 1,
    "marker": "value",
    "template_key": "value"
  }
}
```

```bash
hcloud Config ListBuiltInConformancePackTemplates --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 1,
    "next_marker": null
  },
  "value": [
    {
      "description": "Example of built-in assignment package templates",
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
  ]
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
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
