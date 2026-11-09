# ListGroupMembers

This API is used to obtain the list of members that can be added to a repository group.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/groups/{{group_id}}/members/list`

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
  --access_level
    optional    integer    query    **Definition**
    Access level of members to be filtered. 10: to be reviewed; 20: viewer; 30: developer; 40: administrator; 50: owner
  --join_way
    optional    string    query    **Definition**
    Member adding mode. domain: tenant. normal: common, inherit: inherited.
  --limit
    optional    integer    query    **Definition**
    Number of returned records.
  --offset
    optional    integer    query    **Definition**
    Offset, which starts from 0.
  --query
    optional    string    query    **Definition**
    Member search string.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo ListGroupMembers/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ListGroupMembers/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "group_id": 1
  },
  "query": {
    "access_level": 1,
    "join_way": "value",
    "limit": 1,
    "offset": 1,
    "project_id": "value",
    "query": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo ListGroupMembers/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].id
    integer    **Definition**
    Unique ID.
  [N].source_id
    integer    **Definition**
    Resource ID.
  [N].user_id
    integer    **Definition**
    User ID.
  [N].user_from
    string    **Definition**
    User source.
    **Range**
    1–1,000 characters.
  [N].role_id
    string    **Definition**
    Role ID.
    **Range**
    1–1,000 characters.
  [N].role_name
    string    **Definition**
    Role name.
    **Range**
    1–1,000 characters.
  [N].cn_role_name
    string    **Definition**
    Role name in Chinese.
    **Range**
    1–1,000 characters.
  [N].req_role_id
    string    **Definition**
    Project role ID.
    **Range**
    1–1,000 characters.
  [N].req_role_name
    string    **Definition**
    Project role name.
    **Range**
    1–1,000 characters.
  [N].user_group_id
    string    **Definition**
    Member group ID.
    **Range**
    1–1,000 characters.
  [N].group_name
    string    **Definition**
    Repository group name.
    **Range**
    1–1,000 characters.
  [N].user_name
    string    **Definition**
    Username.
    **Range**
    1–1,000 characters.
  [N].domain_id
    string    **Definition**
    Tenant ID.
    **Range**
    1–1,000 characters.
  [N].domain_name
    string    **Definition**
    Tenant name.
    **Range**
    1–1,000 characters.
  [N].nick_name
    string    **Definition**
    User alias.
    **Range**
    1–1,000 characters.
  [N].is_group_creator
    boolean    **Definition**
    Whether the user is the creator of a repository group.
  [N].is_project_admin
    boolean    **Definition**
    Whether the user is a project administrator.
  [N].path
    string    **Definition**
    Path.
    **Range**
    1–1,000 characters.
  [N].role_chinese_name
    string    **Definition**
    Role name in Chinese.
    **Range**
    1–1,000 characters.
  [N].can_remove
    boolean    **Definition**
    Removable or not.
  [N].access_level
    integer    **Definition**
    Role.
  [N].service_license_status
    integer    **Definition**
    Service license status.
  [N].iam_id
    string    **Definition**
    IAM ID of the user.
    **Range**
    1–1,000 characters.
  [N].current_group_member
    boolean    **Definition**
    Whether the user is a member of the current repository group.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "access_level": 40,
    "can_remove": true,
    "cn_role_name": "Project manager",
    "current_group_member": true,
    "domain_id": "159b65b41ead484d8ddff250a4731781",
    "domain_name": "devcloud_codehub_l00314597_01",
    "group_name": "p_group3",
    "iam_id": "03e2dc950c7441df8d26972e33cadb15",
    "id": 1067730,
    "is_group_creator": false,
    "is_project_admin": false,
    "nick_name": null,
    "path": null,
    "req_role_id": "42501d8587994fb1ace57dc2bd80a51f",
    "req_role_name": "Project manager",
    "role_chinese_name": null,
    "role_id": "42501d8587994fb1ace57dc2bd80a51f",
    "role_name": "Project manager",
    "service_license_status": 1,
    "source_id": 2111919928,
    "user_from": "Project members",
    "user_group_id": null,
    "user_id": 9091,
    "user_name": "03e2dc950c7441df8d26972e33cadb15"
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
