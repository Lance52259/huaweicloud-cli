# ListGroupAddableUserGroups

This API is used to obtain the member groups that can be added to a repository group.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/groups/{{group_id}}/user-groups/addable-list`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --group_id
    required    integer    path    **Definition**
    Repository group ID, which is the numeric ID next to Group ID on the repository group homepage.
    **Default Value**
    N/A
  --project_id
    required    string    query    **Definition**
    You can call the API used to [[query project list](https://support.huaweicloud.com/en-us/api-projectman/ListProjectsV4.html)](tag:hws)[[query project list](https://support.huaweicloud.com/intl/en-us/api-projectman/ListProjectsV4.html)](tag:hws_hk)[[query project list](https://support.huaweicloud.com/intl/en-us/api-projectman/ListProjectsV4.html)](tag:hws_hk_ch)[[query project list](https://support.huaweicloud.com/eu/api-projectman/ListProjectsV4.html)](tag:hws_eu)[query project list](tag:hcs,hcs_sm) to query the project list to obtain the unique 32-character UUID of the project.
    **Range**
    A string that can contain 32 characters.
  --limit
    optional    integer    query    **Definition**
    Number of returned records.
  --offset
    optional    integer    query    **Definition**
    Offset, which starts from 0.
```

## Examples

```bash
hcloud CodeArtsRepo ListGroupAddableUserGroups/v4 --cli-profile=profileName --group_id=1 --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  [N].id
    integer    **Definition:**
    Unique ID.
  [N].name
    string    **Definition:**
    Name.
    **Value range:**
    1 to 1,000 characters.
  [N].user_group_id
    string    **Definition:**
    Member group ID.
    **Value range:**
    1 to 1,000 characters.
  [N].project_id
    string    **Definition:**
    Project ID.
    **Value range:**
    1 to 1,000 characters.
  [N].tenant_id
    string    **Definition:**
    Tenant ID.
    **Value range:**
    1 to 1,000 characters.
  [N].group_type
    string    **Definition:**
    Repository group type.
    **Value range:**
    1 to 1,000 characters.
  [N].member_count
    integer    **Definition:**
    Number of members.
  [N].created_at
    string    **Definition:**
    Creation time.
    **Value range:**
    1 to 1,000 characters.
  [N].updated_at
    string    **Definition:**
    Update time.
    **Value range:**
    1 to 1,000 characters.
```

## Output Examples

### Successful response example (HTTP 201)

```json
[
  {
    "created_at": "2025-06-17T01:45:28.904+08:00",
    "group_type": "normal",
    "id": 291,
    "name": 3123,
    "project_id": "c65b44ca43b04961860e728cb91acfc6",
    "tenant_id": "159b65b41ead484d8ddff250a4731781",
    "updated_at": "2025-06-17T01:45:28.904+08:00",
    "user_group_id": "a89f298bfcfa42a2804920cba6f6e5c2"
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
### Error response example (HTTP 403)

```json
{
  "error_code": "CH.004403",
  "error_msg": "Insufficient permissions. Apply for the required permissions and try again."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
