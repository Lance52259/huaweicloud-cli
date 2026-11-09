# ShowCommitStatistics

This API is used to obtain the commit statistics of a specified branch of the repository.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/repository/commit-statistics`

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
  --branch_name
    required    string    query    **Definition**
    Branch name.
    **Constraints**
    N/A
    **Range**
    1–2,000 characters.
    **Default Value**
    N/A
```

## Examples

```bash
hcloud CodeArtsRepo ShowCommitStatistics/v4 --cli-profile=profileName --repository_id=1 --branch_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  commits.[N].author_name
    string    **Definition**
    Author name.
  commits.[N].date
    string    **Definition**
    Commit date.
  commits.[N].nick_name
    string    **Definition**
    Alias.
  commits.[N].tenant_name
    string    **Definition**
    Tenant name.
  commits.[N].user_name
    string    **Definition**
    Username.
  commits.[N].is_merge
    boolean    **Definition**
    Merged through merge or not.
    **Range**
    - true: through merge.
    - false: not through merge.
  statistics.[N].id
    integer    **Definition**
    Statistics ID.
  statistics.[N].project_id
    integer    **Definition**
    Repository ID.
  statistics.[N].branch
    string    **Definition**
    Branch name.
    **Range**
    1 to 200 bytes
  statistics.[N].user_name
    string    Username
  statistics.[N].add_lines
    integer    **Definition**
    Number of added lines.
  statistics.[N].delete_lines
    integer    **Definition**
    Number of deleted lines.
  statistics.[N].commit_count
    integer    **Definition**
    Total number of commits.
  statistics.[N].created_at
    string    **Definition**
    Earliest commit time.
  statistics.[N].updated_at
    string    **Definition**
    Latest update time.
  total
    integer    **Definition**
    Total number.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "commits": [
    {
      "author_name": "author_name_f4f97c9250c2",
      "date": "2025-06-04T00:00:00Z",
      "is_merge": false,
      "nick_name": "nick_name_317740f50a66",
      "tenant_name": "tenant_name_11e88aeca457",
      "user_name": "user_name_7606b467e7c4"
    }
  ],
  "statistics": [
    {
      "add_lines": 0,
      "branch": "branch_571d7c4b3fe1",
      "commit_count": 0,
      "created_at": "2025-05-28T17:45:03+08:00",
      "delete_lines": 0,
      "id": 0,
      "project_id": 0,
      "updated_at": "2025-06-04T16:37:18+08:00",
      "user_name": "user_name_37e99c1492e0"
    }
  ],
  "total": 1
}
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
