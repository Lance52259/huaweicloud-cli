# ListProjectMergeRequestTemplates

This API is used to obtain the merge request template list of a project.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/projects/{{project_id}}/merge-requests/templates`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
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

```bash
hcloud CodeArtsRepo ListProjectMergeRequestTemplates/v4 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
  project_id
    string    **Definition**:
    Project ID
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
    "id": 2278,
    "is_default": true,
    "is_wip": true,
    "merge_request_title": "title",
    "project_id": "4f96a4f00f17466bab756a2379236c85",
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
