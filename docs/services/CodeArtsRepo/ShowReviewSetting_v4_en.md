# ShowReviewSetting

This API is used to obtain review settings.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/review-setting`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --repository_id
    required    integer    path    **Definition**
    You can call the API used to [[query all repositories of the user](https://support.huaweicloud.com/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws)[[query all repositories of the user](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk)[[query all repositories of the user](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk_ch)[[query all repositories of the user](https://support.huaweicloud.com/eu/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_eu)[query project list](tag:hcs,hcs_sm) to query the project list to obtain the repository ID.
    **Constraints**
    N/A
    **Default Value**
    N/A
  --take_effect
    optional    boolean    query    **Definition**
    Whether to inherit upper-layer configurations.
    **Range**
    - **true**: Return the configurations inherited from the upper layer.
    - **false**: Return only its own configurations.
  --with_default_review_categories
    optional    boolean    query    **Definition**
    Additionally returns review comment types can be selected, as well as preset review comment types.
    **Range**
    - true: returns review comment types can be selected, as well as preset review comment types.
    - false: not to return review comment types can be selected, as well as preset review comment types.
```

## Examples

```bash
hcloud CodeArtsRepo ShowReviewSetting/v4 --cli-profile=profileName --repository_id=1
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
  note_required_attributes.[N].name
    string    **Definition**
    Mandatory field name.
    Description: Body
    Severity: Severity
    Assignee: AssigneeId
    Comment type: ReviewCategories
    Comment module: ReviewModules
  note_required_attributes.[N].is_required
    boolean    **Definition**
    Mandatory or not.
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
  "categories_and_modules_enabled": true,
  "note_required_attributes": [
    {
      "is_required": true,
      "name": "AssigneeId"
    },
    {
      "is_required": true,
      "name": "Body"
    },
    {
      "is_required": true,
      "name": "ReviewCategories"
    },
    {
      "is_required": true,
      "name": "ReviewModules"
    },
    {
      "is_required": true,
      "name": "Severity"
    }
  ],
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
    "Category"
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
### Error response example (HTTP 401)

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "Authentication information expired."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
