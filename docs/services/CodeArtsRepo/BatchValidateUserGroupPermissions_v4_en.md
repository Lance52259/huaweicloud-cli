# BatchValidateUserGroupPermissions

This API is used to obtain permissions of the repository group list specified by the current user.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `POST /v4/user/groups/group-permissions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --[N].group_id
    optional    string    body    **Definition**:
    **Definition**:
    Repository group ID, which is the numeric ID next to Group ID on the repository group homepage.
  --[N].group_name
    optional    string    body    **Definition**:
    Repository group name
    **Value range**:
    1–1,000 characters.
  --[N].project_id
    optional    string    body    **Definition**
    You can call the API used to [[query project list](https://support.huaweicloud.com/en-us/api-projectman/ListProjectsV4.html)](tag:hws)[[query project list](https://support.huaweicloud.com/intl/en-us/api-projectman/ListProjectsV4.html)](tag:hws_hk)[[query project list](https://support.huaweicloud.com/intl/en-us/api-projectman/ListProjectsV4.html)](tag:hws_hk_ch)[[query project list](https://support.huaweicloud.com/eu/api-projectman/ListProjectsV4.html)](tag:hws_eu)[query project list](tag:hcs,hcs_sm) to query the project list to obtain the unique 32-character UUID of the project.
    **Range**
    A string that can contain 32 characters.
```

## Examples

```bash
hcloud CodeArtsRepo BatchValidateUserGroupPermissions/v4 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  [N].can_create_group
    boolean    **Definition**:
    Whether a repository group can be created.
  [N].can_craete_project
    boolean    **Definition**:
    Whether a repository can be created.
  [N].can_set_group
    boolean    **Definition**:
    Whether a repository group can be set.
  [N].group_id
    integer    **Definition**:
    Repository group ID
  [N].group_visibility
    string    **Definition**:
    Visibility. The value can be private or public.
```

## Output Examples

### Successful response example (HTTP 201)

```json
[
  {
    "can_craete_project": true,
    "can_create_group": true,
    "can_set_group": true,
    "group_id": 2111927182,
    "group_visibility": "private"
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
