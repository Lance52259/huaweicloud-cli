# CreateReviewSetting

This API is used to create/update review comment settings.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `POST /v4/repositories/{{repository_id}}/review-settings`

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
  --categories_and_modules_enabled
    optional    boolean    body    **Definition**
    Whether to enable review comment types and modules.
  --is_assignee_id_required
    optional    boolean    body    **Definition**
    Whether to select an assignee.
  --is_review_categories_required
    optional    boolean    body    **Definition**
    Whether to select a comment type.
  --is_review_modules_required
    optional    boolean    body    **Definition**
    Whether to select a comment module.
  --review_customized_categories.[N]
    optional    array<string>    body    **Definition**
    Custom type list.
  --review_default_categories.[N]
    optional    array<string>    body    **Definition**
    Review comment types (key list of selected types).
  --review_modules.[N]
    optional    array<string>    body    **Definition**
    Review comment module.
  --secondary_category_enabled
    optional    boolean    body    **Definition**
    Whether to enable preset review comment types.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo CreateReviewSetting/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo CreateReviewSetting/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "categories_and_modules_enabled": true,
    "is_assignee_id_required": true,
    "is_review_categories_required": true,
    "is_review_modules_required": true,
    "review_customized_categories": [
      {}
    ],
    "review_default_categories": [
      {}
    ],
    "review_modules": [
      {}
    ],
    "secondary_category_enabled": true
  },
  "path": {
    "repository_id": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo CreateReviewSetting/v4 --cli-profile=profileName --cli-jsonInput=request.json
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
