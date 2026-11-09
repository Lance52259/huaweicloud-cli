# ShowRepoLastStatistics

This API is used to obtain the latest member commit statistics for a repository. The 100 most recent committers are shown, from latest to earliest.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/repository/stats/last-statistics`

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
hcloud CodeArtsRepo ShowRepoLastStatistics/v4 --cli-profile=profileName --repository_id=1 --branch_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  event.id
    integer    **Definition**
    Statistics ID.
    **Default Value**
    N/A
  event.user_id
    integer    **Definition**
    User ID.
    **Default Value**
    N/A
  event.project_id
    integer    **Definition**
    Repository ID.
    **Default Value**
    N/A
  event.branch
    string    **Definition**
    Branch name.
    **Range**
    1 to 200 bytes.
    **Default Value**
    N/A
  event.status
    string    **Definition**
    Statistics status.
    **Default Value**
    **0**
  event.stat_date
    string    **Definition**
    Statistics time.
  event.created_at
    string    **Definition**
    Statistics creation time.
  event.updated_at
    string    **Definition**
    Statistics update time.
  total
    integer    **Definition**
    Number of statistics records.
    **Range**
    Min: **0**
    **Default Value**
    **0**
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
  codelines.[N].additions
    integer    **Definition**
    Number of added lines.
    **Range**
    Min: **0**
    **Default Value**
    **0**
  codelines.[N].deletions
    integer    **Definition**
    Number of deleted lines.
    **Range**
    Min: **0**
    **Default Value**
    **0**
  codelines.[N].date
    string    **Definition**
    Date, in the format of **yyyyMMdd**. For example, 20251030.
    **Range**
    N/A
    **Default Value**
    N/A
  count
    integer    **Definition**
    Total number of branch commits.
    **Range**
    Min: **0**
    **Default Value**
    **0**
  all_branch_commits_count
    integer    **Definition**
    Total number of commits in a repository.
    **Range**
    Min: **0**
    **Default Value**
    **0**
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "all_branch_commits_count": 158,
  "codelines": [
    {
      "additions": 742,
      "date": "20251022",
      "deletions": 0
    },
    {
      "additions": 4,
      "date": "20251015",
      "deletions": 20
    }
  ],
  "count": 139,
  "event": {
    "branch": "master",
    "created_at": "2025-09-26T11:22:01+08:00",
    "id": 0,
    "project_id": 0,
    "stat_date": "20250926",
    "status": "finished",
    "updated_at": "2025-09-26T11:22:01+08:00",
    "user_id": 0
  },
  "statistics": [
    {
      "add_lines": 1035,
      "branch": "master",
      "commit_count": 120,
      "created_at": "2025-09-26T11:22:02+08:00",
      "delete_lines": 77,
      "id": 1,
      "project_id": 0,
      "updated_at": "2025-10-22T09:58:36+08:00",
      "user_name": "xx"
    },
    {
      "add_lines": 4,
      "branch": "master",
      "commit_count": 8,
      "created_at": "2025-09-26T11:22:02+08:00",
      "delete_lines": 23,
      "id": 2,
      "project_id": 0,
      "updated_at": "2025-10-15T14:38:33+08:00",
      "user_name": "aa"
    }
  ],
  "total": 2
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
