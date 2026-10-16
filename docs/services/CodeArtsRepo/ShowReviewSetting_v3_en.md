# ShowReviewSetting

Obtaining Review Opinion Settings

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v3
- Request: `GET /v2/repositories/{{repository_id}}/review_setting`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --repository_id
    required    integer    path    Warehouse Short ID
```

## Examples

```bash
hcloud CodeArtsRepo ShowReviewSetting/v3 --cli-profile=profileName --repository_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  error.code
    string    Error Codes
  error.message
    string    Error message
  result.categories_and_modules_enabled
    boolean    Whether to enable the review comment category and module
  result.secondary_category_enabled
    boolean    Enable Level-2 Classification
  result.forbidden_add_to_issue
    boolean    Prohibit Associated Issues
  result.primary_categories.[N].key
    string    key
  result.primary_categories.[N].name_zh
    string    Chinese name
  result.primary_categories.[N].name_en
    string    English name
  result.review_default_categories.[N]
    array<string>    Default Category
  result.review_customized_categories.[N]
    array<string>    user-defined category
  result.review_modules.[N]
    array<string>    Review comment module
  result.source_id
    integer    target ID
  result.source_type
    string    target type
  result.source_path
    string    target path
  result.secondary_category_type
    string    Level-2 Category Type
  result.secondary_categories.[N].key
    string    key
  result.secondary_categories.[N].name_zh
    string    Chinese name
  result.secondary_categories.[N].name_en
    string    English name
  status
    string    Response Status
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "categories_and_modules_enabled": true,
    "primary_categories": [
      {
        "key": "design",
        "name_en": "Code design",
        "name_zh": "Code design"
      },
      {
        "key": "regulations",
        "name_en": "Programming guideline",
        "name_zh": "Programming Military Regulations"
      }
    ],
    "review_customized_categories": [
      "xxx",
      "yyy"
    ],
    "review_default_categories": [
      "design",
      "regulations"
    ],
    "review_modules": [
      "aaa",
      "bbb",
      "ccc"
    ],
    "secondary_category_enabled": false,
    "source_id": 2111699786,
    "source_path": "DevOpsqlcylxm00004/project-test",
    "source_type": "Project"
  },
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
