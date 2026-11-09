# ShowRepoStatisticsSummary

This API is used to obtain the repository statistics overview, including the repository size, number of branches, and number of commits.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/repository/stats/summary`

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
```

## Examples

```bash
hcloud CodeArtsRepo ShowRepoStatisticsSummary/v4 --cli-profile=profileName --repository_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  repo_name
    string    **Definition**
    Repository name.
    **Range**
    1 to 200 bytes.
    **Default Value**
    N/A
  commit_count
    integer    **Definition**
    Number of commits in the default branch.
    **Range**
    Min: **0**
    **Default Value**
    **0**
  repo_size
    string    **Definition**
    Disk space occupied by the repository.
    **Range**
    Min: **0**
    **Default Value**
    **0**
  last_commit_time
    string    **Definition**
    Latest commit date of the repository. The format is **yyyy-MM-dd'T'HH:mm:ssXXX**. For example, 2025-10-30T08:27:43.000Z.
    **Range**
    N/A
    **Default Value**
    N/A
  code_lines
    integer    **Definition**
    Number of lines of code in the default branch.
    **Range**
    Min: **0**
    **Default Value**
    **0**.
  branch_count
    integer    **Definition**
    Number of repository branches.
    **Range**
    Min: **0**
    **Default Value**
    **0**
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "branch_count": 74,
  "code_lines": 946,
  "commit_count": 139,
  "last_commit_time": "2025-10-22T01:58:30Z",
  "repo_name": "repo",
  "repo_size": "376 MB"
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
