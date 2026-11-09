# ListDefaultReviewCategories

This API is used to obtain the default review comment types.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/default-review-categories`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
```

## Examples

```bash
hcloud CodeArtsRepo ListDefaultReviewCategories/v4 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  codehub_default_categories.[N].key
    string    **Definition**
    Review comment type key.
  codehub_default_categories.[N].name_zh
    string    **Definition**
    Review comment type (CN).
  codehub_default_categories.[N].name_en
    string    **Definition**
    Review comment type.
  hicode_default_categories.[N].key
    string    **Definition**
    Review comment type key.
  hicode_default_categories.[N].name_zh
    string    **Definition**
    Review comment type (CN).
  hicode_default_categories.[N].name_en
    string    **Definition**
    Review comment type.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "codehub_default_categories": [
    {
      "key": "realize",
      "name_en": "Realize",
      "name_zh": "Algorithm implementation",
      "sub_categories": null
    }
  ],
  "hicode_default_categories": [
    {
      "key": "code_style",
      "name_en": "Code Style",
      "name_zh": "Programming guideline (code level)",
      "sub_categories": [
        {
          "key": "code_format_or_name",
          "name_en": "Code format/Name",
          "name_zh": "Typesetting and naming",
          "sub_categories": null
        }
      ]
    }
  ]
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "Authentication information expired."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
