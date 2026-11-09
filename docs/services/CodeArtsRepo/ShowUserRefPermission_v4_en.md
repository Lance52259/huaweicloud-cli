# ShowUserRefPermission

This API is used to obtain the branch-level or tag-level permission of the CR repository user.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/user-ref-permission`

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
  --target_ref
    required    string    query    **Definition:**
    Branch or tag name.
    **Constraints:**
    Special characters such as [, \, <, ~, ^, :, ?, *, !, (), ', ", | are not supported. It cannot end with a period (.), slash (/), or .lock. Branches must start with refs or head. Tags must start with refs or tag.
    **Value range:**
    1 to 210 characters.
    **Default value:**
    N/A.
  --action
    optional    string    query    **Definition:**
    Action type, which can be used to query the permission of a specified action.
    - **read**: View.
    - **review**: Review.
    - **approval**: Approve.
    - **create-change**: Create a change request.
    - **merge**: Merge a change request.
    - **create-delete**: Create or delete a branch.
    - **push**: Push.
  --change_request_iid
    optional    integer    query    **Definition:**
    ID of the change request in a repository.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo ShowUserRefPermission/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ShowUserRefPermission/v4 --skeleton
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
    "change_request_iid": 1,
    "target_ref": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo ShowUserRefPermission/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  read.has_permission
    boolean    **Definition:**
    Whether the user has the permissions.
    **Value range:**
    **true**: Yes; **false**: No.
  read.is_protect
    boolean    **Definition:**
    Whether it is protected branches.
    **Value range:**
    **true**: Yes; **false**: No.
  review.has_permission
    boolean    **Definition:**
    Whether the user has the permissions.
    **Value range:**
    **true**: Yes; **false**: No.
  review.is_protect
    boolean    **Definition:**
    Whether it is protected branches.
    **Value range:**
    **true**: Yes; **false**: No.
  approval.has_permission
    boolean    **Definition:**
    Whether the user has the permissions.
    **Value range:**
    **true**: Yes; **false**: No.
  approval.is_protect
    boolean    **Definition:**
    Whether it is protected branches.
    **Value range:**
    **true**: Yes; **false**: No.
  create_change.has_permission
    boolean    **Definition:**
    Whether the user has the permissions.
    **Value range:**
    **true**: Yes; **false**: No.
  create_change.is_protect
    boolean    **Definition:**
    Whether it is protected branches.
    **Value range:**
    **true**: Yes; **false**: No.
  merge.has_permission
    boolean    **Definition:**
    Whether the user has the permissions.
    **Value range:**
    **true**: Yes; **false**: No.
  merge.is_protect
    boolean    **Definition:**
    Whether it is protected branches.
    **Value range:**
    **true**: Yes; **false**: No.
  create_delete.has_permission
    boolean    **Definition:**
    Whether the user has the permissions.
    **Value range:**
    **true**: Yes; **false**: No.
  create_delete.is_protect
    boolean    **Definition:**
    Whether it is protected branches.
    **Value range:**
    **true**: Yes; **false**: No.
  push.has_permission
    boolean    **Definition:**
    Whether the user has the permissions.
    **Value range:**
    **true**: Yes; **false**: No.
  push.is_protect
    boolean    **Definition:**
    Whether it is protected branches.
    **Value range:**
    **true**: Yes; **false**: No.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "approval": {
    "has_permission": true,
    "is_protect": false
  },
  "create_change": {
    "has_permission": true,
    "is_protect": false
  },
  "create_delete": {
    "has_permission": true,
    "is_protect": false
  },
  "merge": {
    "has_permission": true,
    "is_protect": false
  },
  "push": {
    "has_permission": true,
    "is_protect": false
  },
  "read": {
    "has_permission": true,
    "is_protect": false
  },
  "review": {
    "has_permission": true,
    "is_protect": false
  }
}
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
