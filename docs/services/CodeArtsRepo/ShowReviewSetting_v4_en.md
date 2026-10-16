# ShowReviewSetting

This API is used to obtain review settings.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/review-setting`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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
