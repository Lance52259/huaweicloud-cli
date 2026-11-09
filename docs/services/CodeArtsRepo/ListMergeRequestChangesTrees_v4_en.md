# ListMergeRequestChangesTrees

This API is used to obtain the file change list tree of a merge request.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/merge-requests/{{merge_request_iid}}/changes-trees`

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
  --commit_id
    required    string    query    **Definition**
    commit ID.
    **Range**
    1–40 characters.
  --approval_user_id
    optional    integer    query    **Definition**
    Approver ID.
  --from_diff_id
    optional    integer    query    **Definition**
    ID of the source version for file change comparison.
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

Run `hcloud CodeArtsRepo ListMergeRequestChangesTrees/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ListMergeRequestChangesTrees/v4 --skeleton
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
    "approval_user_id": 1,
    "commit_id": "value",
    "from_diff_id": 1,
    "limit": 1,
    "offset": 1,
    "to_diff_id": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo ListMergeRequestChangesTrees/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].can_show_my_approval_files
    boolean    **Definition**
    Display the approval file.
  [N].tree.[N].title
    string    **Definition**
    Change file name.
  [N].tree.[N].level
    integer    **Definition**
    File level.
  [N].tree.[N].file_path
    string    **Definition**
    File path.
  [N].tree.[N].file_type
    string    **Definition**
    File type.
  [N].tree.[N].diff.diff
    string    **Definition**
    Change content.
  [N].tree.[N].diff.new_path
    string    **Definition**
    New change path.
  [N].tree.[N].diff.old_path
    string    **Definition**
    Old change path.
  [N].tree.[N].diff.a_mode
    string    **Definition**
    Old file permissions.
  [N].tree.[N].diff.b_mode
    string    **Definition**
    New file permissions.
  [N].tree.[N].diff.new_file
    boolean    **Definition**
    New file or not.
  [N].tree.[N].diff.renamed_file
    boolean    **Definition**
    Renamed file or not.
  [N].tree.[N].diff.deleted_file
    boolean    **Definition**
    Deleted file or not.
  [N].tree.[N].diff.too_large
    boolean    **Definition**
    Whether the content is too long.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "can_show_my_approval_files": null,
  "tree": [
    {
      "diff": {
        "a_mode": "0",
        "b_mode": "100644",
        "deleted_file": false,
        "diff": "",
        "new_file": true,
        "new_path": "test2",
        "old_path": "test2",
        "renamed_file": false,
        "too_large": false
      },
      "file_path": "test2",
      "file_type": "file",
      "level": 1,
      "title": "test2"
    }
  ]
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
