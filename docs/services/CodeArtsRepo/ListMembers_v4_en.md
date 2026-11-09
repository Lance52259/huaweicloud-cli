# ListMembers

This API is used to obtain repository members.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/members`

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
  --action
    optional    string    query    **Definition**
    Permission action point. Different permission points have different actions.
    **Constraints**
    - repository:create,fork,delete,setting
    - code:push,download
    - member:create,update,delete
    - branch:create,delete
    - tag:create,delete
    - mr:create,update,comment,review,approve,merge,close,reopen
    - label:create,delete,update
  --limit
    optional    integer    query    **Definition**
    Number of returned records.
  --offset
    optional    integer    query    **Definition**
    Offset, which starts from 0.
  --permission
    optional    string    query    **Definition**
    Permission point.
    **Constraints**
    - repository: indicates a repository.
    - code: indicates code.
    - member: indicates member.
    - branch: indicates branch.
    - tag: indicates tag.
    - mr: indicates MR.
    - label: indicates label.
  --search
    optional    string    query    **Definition**
    Query keyword for fuzzy match, such as username, user alias, and tenant name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo ListMembers/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ListMembers/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "repository_id": 1
  },
  "query": {
    "action": "value",
    "limit": 1,
    "offset": 1,
    "permission": "value",
    "search": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo ListMembers/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].user_id
    integer    User ID
  [N].user_iam_id
    string    IAM user ID.
  [N].user_name
    string    Username
  [N].user_nick_name
    string    User alias
  [N].tenant_name
    string    Tenant name
  [N].tenant_id
    string    Tenant ID
  [N].is_repo_creator
    integer    Repository owner or not
  [N].is_group_creator
    integer    Parent repository group owner or not
  [N].is_Project_admin
    integer    Project administrator or not
  [N].project_role_name
    string    Project role name
  [N].repository_role_name
    string    Repository role name
  [N].repository_role_Id
    string    Repository role ID
  [N].member_source
    string    Name of the member group from which members come
  [N].member_group_source
    string    Name of the upper-level repository group from which members come
  [N].member_source_id
    string    Member source ID, which can be a repository group ID or member group ID
  [N].service_license_status
    integer    Member service-level permission status. 1: in use; 0: disabled
  [N].action_enabled
    boolean    Whether the member has the corresponding permission. true: yes; false: no
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "action_enabled": true,
    "id": "5765703695634b32a2ad0016d8938281",
    "is_Project_admin": 1,
    "is_group_creator": 0,
    "is_repo_creator": 1,
    "member_group_source": "group name",
    "member_source": "user group name",
    "member_source_id": 2111842051,
    "project_role_name": "Developer",
    "repository_role_Id": "4a6a226613c84c1199413983a63acf77",
    "repository_role_name": "Developer",
    "service_license_status": 1,
    "tenant_id": "159b65b41ead484d8ddff250a4731781",
    "tenant_name": "tenant_example",
    "user_iam_id": "9ce763c569e54df38804944fe597ba72",
    "user_id": 10323,
    "user_name": "test_name",
    "user_nick_name": "test"
  }
]
```
### Error response example (HTTP 401)

```json
{
  "error_code": "CH.00000001",
  "error_msg": "User authentication info not found."
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "CH.00401008",
  "error_msg": "Insufficient permissions. Apply for the required permissions and try again."
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "CH.00402000",
  "error_msg": "The repository does not exist. Check and try again."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
