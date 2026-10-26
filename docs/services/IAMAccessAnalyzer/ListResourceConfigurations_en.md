# ListResourceConfigurations

This API is used to list the resource analysis configuration of a specified analyzer.

- Service: IAMAccessAnalyzer (IAMAccessAnalyzer)
- API Version: v1
- Request: `GET /v5/analyzers/{{analyzer_id}}/resource-configurations`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --analyzer_id
    required    string    path    Unique identifier of an analyzer
  --limit
    optional    integer    query    Maximum number of results on a page
  --marker
    optional    string    query    Page marker
```

## Examples

```bash
hcloud IAMAccessAnalyzer ListResourceConfigurations --cli-profile=profileName --analyzer_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 1
  },
  "resource_configurations": [
    {
      "actions": [
        "iam:agencies:create"
      ],
      "resource": "iam::{domain_id}:agency:{agency_name}"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "encoded_authorization_message": "string",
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
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
