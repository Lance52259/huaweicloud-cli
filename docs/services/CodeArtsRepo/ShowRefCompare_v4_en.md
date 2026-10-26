# ShowRefCompare

This API is used for branch, tag, and commit comparison.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/compare`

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
  --from
    required    string    query    **Definition**
    Name of the branch, label, or commit ID to be compared.
    **Range**
    1–100,000 characters.
  --to
    required    string    query    **Definition**
    Name of the branch, label, or ID of the commit to be stopped for comparison.
    **Range**
    1–100,000 characters.
  --additional_fields
    optional    string    query    **Definition**
    Returns different results based on the given parameters.
    **Range**
    - change_lines, number of changed lines.
  --compare_type
    optional    string    query    **Definition**
    Comparison type.
    **Range**
    - branch: indicates branch.
    - commit: indicates commit.
    - tag: indicates label.
  --file_path
    optional    string    query    **Definition**
    Returns different results based on the given file path. If the file has been renamed, file_path must contain old_path and new_path, for example, "file_path=old_path,new_path".
    **Range**
    1–100,000 characters.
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
  --only_count
    optional    boolean    query    **Definition**
    Whether to return only results containing the commit count and difference count.
    **Range**
    - true: return only results containing the commit count and difference count are returned.
    - false: return result information according to the compare_view parameter.
  --straight
    optional    boolean    query    **Definition**
    Comparison method.
    **Range**
    - true: direct comparison between 'from' and 'to' ('from'..'to').
    - false: use merge base for comparison ('from'...'to').
  --target_id
    optional    integer    query    **Definition**
    Target repository of the MR. The default value is the repository ID.
  --view
    optional    string    query    **Definition**
    Whether to ignore the change of blank quantity.
    **Range**
    - count: indicates count of number.
    - commits: indicates commit information.
    - diffs: indicates difference information.
    - files: indicates file information.
    - commits and diffs: indicate commit information and difference information.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo ShowRefCompare/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ShowRefCompare/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "repository_id": 1
  },
  "query": {
    "additional_fields": "value",
    "compare_type": "value",
    "file_path": "value",
    "from": "value",
    "ignore_whitespace_change": true,
    "limit": 1,
    "offset": 1,
    "only_count": true,
    "straight": true,
    "target_id": 1,
    "to": "value",
    "view": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo ShowRefCompare/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "added_lines": 2,
  "commit": {
    "author_avatar_url": "https://test",
    "author_email": "test@example.com",
    "author_name": "test",
    "authored_date": "2024-10-25T09:28:10Z",
    "committed_date": "2024-10-25T09:28:10Z",
    "committer_avatar_url": "https://test",
    "committer_email": "test@example.com",
    "committer_name": "test_name",
    "created_at": "2024-10-25T09:28:10Z",
    "gpg_primary_key_id": "",
    "id": "1690246aeae929d672740fc4951db94ae635e493",
    "message": "Connect MySQL to \\n\\nChange-Id: I06d0995d1362beff8ed530.",
    "open_gpg_verified": null,
    "parent_ids": "[test01,test02]",
    "relate_url": null,
    "short_id": "123",
    "title": "test",
    "verification_status": 0
  },
  "commits": null,
  "commits_count": 2,
  "compare_same_ref": null,
  "compare_timeout": null,
  "conflict_files": null,
  "diffs": null,
  "diffs_count": 2,
  "diffs_files": null,
  "removed_lines": 2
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
