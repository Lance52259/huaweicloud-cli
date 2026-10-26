# ListMergeRequestTemplates

This API is used to obtain the merge request template list.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/merge-requests/templates`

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
  --view
    required    string    query    **Definition**
    Range returned by the result set.
    **Range**
    - default: returns the template whose name is "default template".
    - list: returns the template list.
  --limit
    optional    integer    query    **Definition**
    Number of returned records.
  --offset
    optional    integer    query    **Definition**
    Offset, which starts from 0.
  --template_name
    optional    string    query    **Definition**
    Name of the template to be searched for.
    **Range**
    1–100,000 characters.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo ListMergeRequestTemplates/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ListMergeRequestTemplates/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "repository_id": 1
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "template_name": "value",
    "view": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo ListMergeRequestTemplates/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  auto_extract_mr_title
    integer    **Definition**
    Auto extract MR title.
    0: not extract
    1: extract commit message
    2: extract the E2E ticket title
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
  description
    string    **Definition**
    Description.
  id
    integer    **Definition**
    Primary key ID of an MR template.
  is_default
    boolean    **Definition**
    Whether to set as the default template.
  is_wip
    boolean    **Definition**
    Whether to add [WIP] to the title.
  merge_request_title
    string    **Definition**
    MR title. (This parameter is valid when the MR title is not auto extracted.)
  template_name
    string    **Definition**
    Template name.
  updated_at
    string    **Definition**
    Update time.
  from
    string    -
  from.group_id
    integer    **Definition**: 
    Repository group ID. If the value does not come from a repository group, the value is **null**.
  from.path
    string    **Definition**
    Source URL. You can click the URL to go to the merge request template settings of the project, repository group, or repository.
  from.project_id
    string    **Definition**:
    Project ID. If the value does not come from a project, the value is **null**.
  from.repository_id
    integer    **Definition**: 
    Repository ID. If the value does not come from a repository, the value is **null**.
  from.type
    string    **Definition**
    **repository**: Settings are from the repository.
    **group**: Settings are inherited from the repository group.
    **project**: Settings are inherited from the project.
  repository_id
    integer    **Definition**:
    Repository ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "auto_extract_mr_title": 0,
    "created_at": "2025-03-06T19:56:21+08:00",
    "creator": {
      "avatar_url": null,
      "email": "liujian@example.com",
      "id": 9124,
      "name": "example_name",
      "name_cn": "example_name",
      "nick_name": "dev",
      "state": "active",
      "tenant_name": "example_name",
      "username": "c369c68f1ff84679b5a8ed904d8bff1c",
      "web_url": "https://example.com/c369c68f1ff84679b5a8ed904d8bff1c"
    },
    "description": "description",
    "from": null,
    "id": 2278,
    "is_default": true,
    "is_wip": true,
    "merge_request_title": "title",
    "repository_id": 2111987241,
    "template_name": "name",
    "updated_at": "2025-03-06T19:56:21+08:00"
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
