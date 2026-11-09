# ShowProjectReviewSettings

This API is used to obtain the project review comment settings (excluding mandatory items).

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/projects/{{project_id}}/review-settings`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud CodeArtsRepo ShowProjectReviewSettings/v4 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  categories_and_modules_enabled
    boolean    **Definition**
    Whether to enable review comment types and modules.
  secondary_category_enabled
    boolean    **Definition**
    Whether to enable preset review comment types.
  primary_categories.[N].key
    string    **Definition**
    Review comment type key.
  primary_categories.[N].name_zh
    string    **Definition**
    Review comment type (CN).
  primary_categories.[N].name_en
    string    **Definition**
    Review comment type.
  review_default_categories.[N]
    array<string>    **Definition**
    Review comment type keys (selected).
  review_customized_categories.[N]
    array<string>    **Definition**
    Custom types.
  review_modules.[N]
    array<string>    **Definition**
    Review comment module.
  secondary_category_type
    string    **Definition**
    Preset review comment categories. (Returned when the relevant feature is enabled. **HiCode** is returned by default.)
  secondary_categories.[N].key
    string    **Definition**
    Review comment type key.
  secondary_categories.[N].name_zh
    string    **Definition**
    Review comment type (CN).
  secondary_categories.[N].name_en
    string    **Definition**
    Review comment type.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "categories_and_modules_enabled": true,
  "primary_categories": [
    {
      "key": "realize",
      "name_en": "Algorithm",
      "name_zh": "Algorithm implementation"
    },
    {
      "key": "design",
      "name_en": "Code design",
      "name_zh": "Code design"
    }
  ],
  "review_customized_categories": [
    "Type"
  ],
  "review_default_categories": [
    "realize",
    "design"
  ],
  "review_modules": [
    "Module"
  ],
  "secondary_category_enabled": false
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CH.00405011",
  "error_msg": "Request error."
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
