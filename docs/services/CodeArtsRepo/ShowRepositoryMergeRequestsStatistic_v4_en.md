# ShowRepositoryMergeRequestsStatistic

This API is used to obtain repository merge request statistics.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/merge-requests/statistic`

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
  --iids
    required    string    query    **Definition**
    MR IID.
  --fields
    optional    string    query    **Definition**
    Statistical fields.
    **Constraints**
    - commits_count: number of commits
    - changed_files_count: number of file changes
    - notes_count: number of review comments
    - changed_lines_count: number of changed lines of code
```

## Examples

```bash
hcloud CodeArtsRepo ShowRepositoryMergeRequestsStatistic/v4 --cli-profile=profileName --repository_id=1 --iids=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].id
    integer    MR ID
  [N].iid
    integer    MR No.
  [N].title
    string    MR title
  [N].state
    string    MR status
  [N].commits_count
    integer    Number of MR commits
  [N].changed_files_count
    string    Number of changed MR files
  [N].notes_count.notes_count
    integer    Total number of review comments
  [N].notes_count.unresolved_notes_count
    integer    Number of unresolved review comments
  [N].notes_count.already_resolved_count
    integer    Number of resolved review comments
  [N].notes_count.need_resolved_count
    integer    Total number of review comments to be resolved
  [N].changed_lines_count.added_lines
    integer    Lines of code added in an MR
  [N].changed_lines_count.removed_lines
    integer    Lines of code deleted in an MR
  [N].merge_error
    string    MR merge exception information
  [N].json_merge_error
    object    MR merge exception information
  [N].votes
    integer    MR scores
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "changed_files_count": "3",
  "changed_lines_count": 3,
  "commits_count": 3,
  "id": 47858,
  "iid": 1,
  "json_merge_error": null,
  "merge_error": null,
  "notes_count": 3,
  "state": "closed",
  "title": "Create file d",
  "votes": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CH.00405011",
  "error_msg": "Request error."
}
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
