# ShowCommitStatistics

This API is used to obtain the commit statistics of a specified branch of the repository.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/repository/commit-statistics`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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
