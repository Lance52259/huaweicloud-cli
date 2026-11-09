# ShowDiffCommit

This API is used to obtain commit differences.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/repository/commits/diff`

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
  --ignore_whitespace_change
    optional    boolean    query    **Definition**
    Whether to ignore the change of blank quantity.
    **Range**
    - true: ignore the change of blank quantity.
    - false: not to ignore the change of blank quantity.
  --limit
    optional    integer    query    **Definition**
    Number of returned records.
  --not_statistic
    optional    boolean    query    **Definition**
    Whether to return the statistics quantity.
    **Range**
    - true: not to return the statistics quantity.
    - false: return the statistics quantity.
  --offset
    optional    integer    query    **Definition**
    Offset, which starts from 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo ShowDiffCommit/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ShowDiffCommit/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "repository_id": 1
  },
  "query": {
    "ignore_whitespace_change": true,
    "limit": 1,
    "not_statistic": true,
    "offset": 1,
    "sha": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo ShowDiffCommit/v4 --cli-profile=profileName --cli-jsonInput=request.json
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
    **Range**
    N/A.
  removed_lines
    integer    **Definition**
    Number of deleted lines.
    **Range**
    N/A.
  change_file_count
    integer    **Definition**
    Number of changed files.
    **Range**
    N/A.
  change_line_count
    integer    **Definition**
    Number of changed lines.
    **Range**
    N/A.
  too_large
    boolean    **Definition**
    Large file or not.
    **Range**
    - true: large file.
    - false: not a large file
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "added_lines": 0,
  "change_file_count": 0,
  "change_line_count": 0,
  "diff_refs": {
    "base_sha": "360fc59f6ed8e90b8fa52dd4d31e65d966dc763d",
    "head_sha": "d315e5f6dc66cdc7377dc65b14a835f153b6406c",
    "start_sha": "360fc59f6ed8e90b8fa52dd4d31e65d966dc763d"
  },
  "diffs": null,
  "removed_lines": 0,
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
