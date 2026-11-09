# UpdateBranchName

This API is used to rename a branch.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `PUT /v4/repositories/{{repository_id}}/repository/branch`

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
  --new_branch
    required    string    body    **Definition**
    New branch name.
    **Constraints**
    Do not start with a hyphen (-), period (.) or refs/heads/refs/remotes/. Do not enter spaces or special characters such as [ \ < ~ ^ : ? * ! ( ) ' " |. Do not end with / .lock.
    **Range**
    1–200 characters.
    **Default Value**
    N/A.
  --old_branch
    required    string    body    **Definition**
    Name of the branch to be based on.
    **Constraints**
    Do not start with a hyphen (-), period (.) or refs/heads/refs/remotes/. Do not enter spaces or special characters such as [ \ < ~ ^ : ? * ! ( ) ' " |. Do not end with / .lock.
    **Range**
    1–200 characters.
    **Default Value**
    N/A.
```

## Examples

```bash
hcloud CodeArtsRepo UpdateBranchName/v4 --cli-profile=profileName --repository_id=1 --new_branch=value --old_branch=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  old_branch_name
    string    **Definition**
    Old branch name.
    **Constraints**
    Do not start with a hyphen (-), period (.) or refs/heads/refs/remotes/. Do not enter spaces or special characters such as [ \ < ~ ^ : ? * ! ( ) ' " |. Do not end with / .lock.
    **Range**
    1–200 characters.
    **Default Value**
    N/A.
  old_branch_commit_id
    string    **Definition**
    ID of the latest commit of the old branch.
    **Constraints**
    N/A.
    **Range**
    N/A.
    **Default Value**
    N/A.
  new_branch_name
    string    **Definition**
    New branch name.
    **Constraints**
    Do not start with a hyphen (-), period (.) or refs/heads/refs/remotes/. Do not enter spaces or special characters such as [ \ < ~ ^ : ? * ! ( ) ' " |. Do not end with / .lock.
    **Range**
    1–200 characters.
    **Default Value**
    N/A.
  new_branch_commit_id
    string    **Definition**
    ID of the latest commit of the new branch.
    **Constraints**
    N/A.
    **Range**
    N/A.
    **Default Value**
    N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "new_branch_commit_id": "11526aa1624f5f173b85673010b4c249bb5756a5",
  "new_branch_name": "123test",
  "old_branch_commit_id": "11526aa1624f5f173b85673010b4c249bb5756a5",
  "old_branch_name": "123"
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
  "error_msg": "Insufficient permissions. Apply for the required permission and try again."
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "CH.004404",
  "error_msg": "Group Not Found"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
