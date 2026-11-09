# ListMergeRequestChanges

This API is used to obtain the merge request file change list.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/merge-requests/{{merge_request_iid}}/changes`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --merge_request_iid
    required    integer    path    **Definition**
    MR internal ID (IID).
  --repository_id
    required    integer    path    **Definition**
    You can call the API used to [[query all repositories of the user](https://support.huaweicloud.com/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws)[[query all repositories of the user](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk)[[query all repositories of the user](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk_ch)[[query all repositories of the user](https://support.huaweicloud.com/eu/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_eu)[query project list](tag:hcs,hcs_sm) to query the project list to obtain the repository ID.
    **Constraints**
    N/A
    **Default Value**
    N/A
  --file_path
    required    string    query    **Definition**
    File path.
    **Range**
    1–10,000 characters.
  --force_encode
    optional    boolean    query    **Definition**
    Whether to forcibly convert the file content to the UTF-8 format.
    **Constraints**
    - true: forcibly convert the file content to the UTF-8 format.
    - false: not to forcibly convert the file content to the UTF-8 format.
  --from_diff_id
    optional    integer    query    **Definition**
    ID of the source version for file change comparison.
  --ignore_whitespace_change
    optional    boolean    query    **Definition**
    Whether to ignore the change of blank quantity.
    **Range**
    - true: ignore the change of blank quantity.
    - false: not to ignore the change of blank quantity.
  --limit
    optional    integer    query    **Definition**
    Number of returned records.
  --offset
    optional    integer    query    **Definition**
    Offset, which starts from 0.
  --to_diff_id
    optional    integer    query    **Definition**
    ID of the target version for file change comparison.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo ListMergeRequestChanges/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ListMergeRequestChanges/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "merge_request_iid": 1,
    "repository_id": 1
  },
  "query": {
    "file_path": "value",
    "force_encode": true,
    "from_diff_id": 1,
    "ignore_whitespace_change": true,
    "limit": 1,
    "offset": 1,
    "to_diff_id": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo ListMergeRequestChanges/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].sha
    string    Commit ID of the target version of the current change
  [N].change_count
    integer    Number of changed files
  [N].diff_refs.base_sha
    string    Commit ID of the common ancestor shared by target and source branches
  [N].diff_refs.head_sha
    string    Latest commit ID of the source branch
  [N].diff_refs.start_sha
    string    Latest commit ID of the target branch
  [N].added_lines
    integer    New line
  [N].removed_lines
    integer    Deleted line
  [N].changes.[N].file_path
    string    File path
  [N].changes.[N].old_path
    string    Change file source branch path
  [N].changes.[N].new_path
    string    Change file target branch path
  [N].changes.[N].a_mode
    string    Old file permissions
  [N].changes.[N].b_mode
    string    New file permissions
  [N].changes.[N].mode_changed
    boolean    Whether the file permission is changed
  [N].changes.[N].file_type
    string    File type
  [N].changes.[N].new_file
    boolean    New file or not
  [N].changes.[N].renamed_file
    boolean    Renamed file or not
  [N].changes.[N].deleted_file
    boolean    Deleted file or not
  [N].changes.[N].diff
    string    Change file content
  [N].changes.[N].binary
    boolean    Binary file or not
  [N].changes.[N].too_large
    boolean    Large file or not
  [N].changes.[N].collapsed
    boolean    Folded file or not
  [N].changes.[N].added_lines
    integer    New lines in a file
  [N].changes.[N].removed_lines
    integer    Lines deleted from the file
  [N].changes.[N].content_sha
    string    Latest commit ID of the file
  [N].changes.[N].diff_refs.base_sha
    string    Commit ID of the common ancestor shared by target and source branches
  [N].changes.[N].diff_refs.head_sha
    string    Latest commit ID of the source branch
  [N].changes.[N].diff_refs.start_sha
    string    Latest commit ID of the target branch
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "added_lines": null,
  "author": {
    "email": "e2dd5152774149298b749e245523bc78@example.com",
    "id": 10311,
    "name": "repo_xuxu",
    "name_cn": "repo_xuxu",
    "nick_name": "repo_xx",
    "state": "active",
    "tenant_name": "example_name",
    "username": "e2dd5152774149298b749e245523bc78",
    "web_url": "https://example.com/e2dd5152774149298b749e245523bc78"
  },
  "change_count": 1,
  "changes": [
    {
      "a_mode": 33188,
      "added_lines": 1,
      "b_mode": 33188,
      "binary": false,
      "collapsed": false,
      "content_sha": "7817fb2d9d65e64389ce4cebc542aa2948f45da5",
      "deleted_file": false,
      "diff": "@@ -1,3 +1,3 @@\\n-dev1111\\n+dev11112222222333\\n",
      "diff_refs": {
        "base_sha": "ee792e378901e39008c6cbdd5bf01b056ba56e9b",
        "head_sha": "7817fb2d9d65e64389ce4cebc542aa2948f45da5",
        "start_sha": "283ae4a61aefac2c6c559544ca2af6d1a85ee02b"
      },
      "file_path": "dev",
      "file_type": "text_type",
      "mode_changed": false,
      "new_file": false,
      "new_path": "dev",
      "old_path": "dev",
      "removed_lines": 1,
      "renamed_file": false,
      "too_large": false
    }
  ],
  "create_at": "2025-02-18T15:20:50+08:00",
  "description": "merge \\\"dev\\\" into \\\"master\\\"\\nUpdate dev",
  "diff_refs": {
    "base_sha": "ee792e378901e39008c6cbdd5bf01b056ba56e9b",
    "head_sha": "7817fb2d9d65e64389ce4cebc542aa2948f45da5",
    "start_sha": "283ae4a61aefac2c6c559544ca2af6d1a85ee02b"
  },
  "id": 61415,
  "removed_lines": null,
  "repository_id": 2111784689,
  "sha": "7817fb2d9d65e64389ce4cebc542aa2948f45da5",
  "source_branch": "dev",
  "state": "opened",
  "target_branch": "master",
  "title": "Update dev",
  "update_at": "2025-02-26T14:45:45+08:00",
  "web_url": "https://example.com/yx_test_repo_yangxu00001/author_approval_test/merge_requests/12"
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
