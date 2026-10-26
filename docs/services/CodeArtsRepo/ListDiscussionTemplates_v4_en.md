# ListDiscussionTemplates

This API is used to obtain the review comment template list.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/discussion/templates`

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
  --is_default
    optional    boolean    query    **Definition**
    Whether to return the default template.
  --limit
    optional    integer    query    **Definition**
    Number of returned records.
  --offset
    optional    integer    query    **Definition**
    Offset, which starts from 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo ListDiscussionTemplates/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ListDiscussionTemplates/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "repository_id": 1
  },
  "query": {
    "is_default": true,
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo ListDiscussionTemplates/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  assignee
    string    -
  assignee.id
    integer    **Definition**
    User ID.
  assignee.name
    string    **Definition**
    Username.
  assignee.username
    string    **Definition**
    Username.
  assignee.avatar_path
    string    User profile picture path
  assignee.avatar_url
    string    User profile picture URL
  assignee.email
    string    User email
  assignee.error_message
    string    **Definition**
    When some query APIs detect that the user permission in the transfer parameter is insufficient or the user does not exist, the user is returned but the field is not empty for information.
  assignee.name_cn
    string    Username (CN)
  assignee.nick_name
    string    User alias
  assignee.service_license_status
    integer    Service-level permission status. 0: disabled; 1: enabled
  assignee.state
    string    **Definition**:
    User status
    **Value range**:
    - active: available account
    - blocked: locked user
    - error: The user is not found
  assignee.tenant_name
    string    Tenant name
  assignee.web_url
    string    User homepage
  assignee_id
    integer    **Definition**
    Default assignee.
  categories
    string    **Definition**
    Comment type key.
  categories_cn
    string    **Definition**
    Comment type (CN).
  categories_en
    string    **Definition**
    Comment type.
  created_at
    string    **Definition**
    Creation time.
  creator
    string    -
  creator.id
    integer    **Definition**
    User ID.
  creator.name
    string    **Definition**
    Username.
  creator.username
    string    **Definition**
    Username.
  creator.avatar_path
    string    User profile picture path
  creator.avatar_url
    string    User profile picture URL
  creator.email
    string    User email
  creator.error_message
    string    **Definition**
    When some query APIs detect that the user permission in the transfer parameter is insufficient or the user does not exist, the user is returned but the field is not empty for information.
  creator.name_cn
    string    Username (CN)
  creator.nick_name
    string    User alias
  creator.service_license_status
    integer    Service-level permission status. 0: disabled; 1: enabled
  creator.state
    string    **Definition**:
    User status
    **Value range**:
    - active: available account
    - blocked: locked user
    - error: The user is not found
  creator.tenant_name
    string    Tenant name
  creator.web_url
    string    User homepage
  creator_id
    integer    **Definition**
    Template author ID.
  description
    string    **Definition**
    Description.
  id
    integer    **Definition**
    Review comment template primary key ID.
  is_default
    boolean    **Definition**
    Whether to set as the default template.
  modules
    array    **Definition**
    Review comment module.
  review_severity
    string    **Definition**
    Severity key.
  template_name
    string    **Definition**
    Template name.
  updated_at
    string    **Definition**
    Update time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "assignee": {
      "avatar_url": null,
      "email": "liujian@example.com",
      "id": 9124,
      "name": "example_name",
      "name_cn": "example_name",
      "nick_name": "beta_dv",
      "state": "active",
      "tenant_name": "example_name",
      "username": "c369c68f1ff84679b5a8ed904d8bff1c",
      "web_url": "https://example.com/c369c68f1ff84679b5a8ed904d8bff1c"
    },
    "assignee_id": 9124,
    "categories": "realize",
    "categories_en": "Algorithm",
    "categories_zh": "Algorithm implementation",
    "created_at": "2025-06-12T14:56:09.057+08:00",
    "creator": {
      "avatar_url": null,
      "email": "liujian@example.com",
      "id": 9124,
      "name": "example_name",
      "name_cn": "example_name",
      "nick_name": "beta_dv",
      "state": "active",
      "tenant_name": "example_name",
      "username": "c369c68f1ff84679b5a8ed904d8bff1c",
      "web_url": "https://example.com/c369c68f1ff84679b5a8ed904d8bff1c"
    },
    "creator_id": 9124,
    "description": "Description.",
    "id": 11107,
    "is_default": false,
    "modules": null,
    "review_severity": "suggestion",
    "template_name": "template",
    "updated_at": "2025-06-12T14:56:09.057+08:00"
  }
]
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
