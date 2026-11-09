# ShowCommitDiffMetadata

This API is used to obtain the file change metadata introduced by a commit.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/repository/commits/diff-metadata`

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
  --sha
    required    string    query    **Definition**
    Branch name, tag name, or commit ID.
```

## Examples

```bash
hcloud CodeArtsRepo ShowCommitDiffMetadata/v4 --cli-profile=profileName --repository_id=1 --sha=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  diffs.[N].old_path
    string    Old file
  diffs.[N].new_path
    string    New file
  diffs.[N].a_mode
    string    Old file type.
  diffs.[N].b_mode
    string    New file type
  diffs.[N].file_path
    string    File path
  diffs.[N].new_file
    boolean    New or not
  diffs.[N].file_type
    string    File type
  diffs.[N].renamed_file
    boolean    Rename or not
  diffs.[N].deleted_file
    boolean    Whether to delete a file
  diffs.[N].diff
    string    Comparison result
  diffs.[N].binary
    boolean    Binary or not
  diffs.[N].too_large
    boolean    Whether the file is too large
  diffs.[N].collapsed
    boolean    Collapsed or not
  diffs.[N].line_count.[N]
    array<integer>    Line number
  diffs.[N].added_lines
    integer    Number of added lines
  diffs.[N].removed_lines
    integer    Number of deleted lines
  diff_refs.base_sha
    string    **Definition**
    Base commit hash of the target branch.
    **Range**
    N/A.
  diff_refs.head_sha
    string    **Definition**
    Latest commit hash of the source branch.
    **Range**
    N/A.
  diff_refs.start_sha
    string    **Definition**
    Commit hash at the start of an MR, which is usually the same as base_sha.
    **Range**
    N/A.
  added_lines
    integer    **Definition**
    Number of added lines.
  removed_lines
    integer    **Definition**
    Number of deleted lines.
  change_file_count
    integer    **Definition**
    Number of modified files.
  change_line_count
    integer    **Definition**
    Number of changed lines.
  too_large
    boolean    **Definition**
    Large file or not.
    **Range**
    - true: large file.
    - false: not a large file
  blob_id
    string    **Definition**
    Blob file ID.
    **Constraints**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "added_lines": 0,
  "change_file_count": 1,
  "change_line_count": 1,
  "diff_refs": null,
  "diffs": [
    {
      "a_mode": "100644",
      "added_lines": 0,
      "b_mode": "0",
      "binary": null,
      "blob_id": null,
      "collapsed": null,
      "deleted_file": false,
      "diff": null,
      "file_path": "test",
      "file_type": null,
      "line_count": null,
      "new_file": true,
      "new_path": "date2",
      "old_path": "date2",
      "removed_lines": 1,
      "renamed_file": false,
      "too_large": null
    }
  ],
  "removed_lines": 1,
  "too_large": false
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
