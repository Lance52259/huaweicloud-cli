# ShowCommitFileDiff

This API is used to obtain the change content of a specified file introduced by a commit.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/repository/commits/file-diff`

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
  --old_path
    optional    string    query    **Definition**
    Path of the file before renaming.
    **Range**
    1–100,000 characters.
  --path
    optional    string    query    **Definition**
    File path.
    **Range**
    1–100,000 characters.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo ShowCommitFileDiff/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ShowCommitFileDiff/v4 --skeleton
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
    "old_path": "value",
    "path": "value",
    "sha": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo ShowCommitFileDiff/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].old_path
    string    **Definition**
    Old file name.
    **Range**
    1–10,000 characters.
  [N].new_path
    string    **Definition**
    New file name.
    **Range**
    1–10,000 characters.
  [N].a_mode
    string    **Definition**
    Old file permissions.
  [N].b_mode
    string    **Definition**
    New file permissions.
  [N].new_file
    boolean    **Definition**
    New file or not.
    **Range**
    - true: new file.
    - false: not a new file
  [N].renamed_file
    boolean    **Definition**
    Renamed file or not.
    **Range**
    - true: renamed file.
    - false: not a renamed file
  [N].deleted_file
    boolean    **Definition**
    Deleted file or not.
    **Range**
    - true: deleted file.
    - false: non-deleted file.
  [N].diff
    string    **Definition**
    Difference information.
  [N].too_large
    boolean    **Definition**
    Large file or not.
    **Range**
    - true: large file.
    - false: not a large file
  [N].added_lines
    integer    **Definition**
    Number of added lines.
  [N].removed_lines
    integer    **Definition**
    Number of deleted lines.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "a_mode": "100644",
  "added_lines": 0,
  "b_mode": "0",
  "deleted_file": true,
  "diff": "@@ -1 +0,0 @@\\n-11\\n\\\\ No newline at end of file",
  "new_file": false,
  "new_path": "date2",
  "old_path": "date2",
  "removed_lines": 1,
  "renamed_file": false,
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
