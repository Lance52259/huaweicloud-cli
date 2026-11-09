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

Successful response (HTTP 200) fields:

```text
  commit.id
    string    id
  commit.message
    string    Message
  commit.parent_ids.[N]
    array<string>    Parent node commit ID
  commit.authored_date
    string    Time when the branch was created.
  commit.author_name
    string    Creator name
  commit.author_email
    string    Creator's email.
  commit.committed_date
    string    Code commit date and time
  commit.committer_name
    string    Committer name
  commit.committer_email
    string    Committer email
  commit.open_gpg_verified
    boolean    Whether to enable the GPG verification
  commit.verification_status
    integer    Verification status
  commit.gpg_primary_key_id
    string    Identifier of the GPG public key
  commit.name
    string    Username
  commit.gpg_nick_name
    string    Alias
  commit.gpg_tenant_name
    string    Tenant name
  commit.gpg_user_name
    string    Information about a specific GPG user
  commit.short_id
    string    Short ID
  commit.created_at
    string    Creation time
  commit.title
    string    Title
  commit.author_avatar_url
    string    author_avatar_url
  commit.committer_avatar_url
    string    committer_avatar_url
  commit.relate_url.[N].related_id
    string    Associated work item ID
  commit.relate_url.[N].related_url
    string    Associated work item URL
  commit.nick_name
    string    Title
  commit.tenant_name
    string    tenant_name
  commit.user_name
    string    Username
  commit.author_id
    integer    Author ID.
  commits.[N]
    array<object>    Commit information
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
  diffs_files.[N].old_path
    string    Old file
  diffs_files.[N].new_path
    string    New file
  diffs_files.[N].a_mode
    string    Old file type.
  diffs_files.[N].b_mode
    string    New file type
  diffs_files.[N].file_path
    string    File path
  diffs_files.[N].new_file
    boolean    New or not
  diffs_files.[N].file_type
    string    File type
  diffs_files.[N].renamed_file
    boolean    Rename or not
  diffs_files.[N].deleted_file
    boolean    Whether to delete a file
  diffs_files.[N].diff
    string    Comparison result
  diffs_files.[N].binary
    boolean    Binary or not
  diffs_files.[N].too_large
    boolean    Whether the file is too large
  diffs_files.[N].collapsed
    boolean    Collapsed or not
  diffs_files.[N].line_count.[N]
    array<integer>    Line number
  diffs_files.[N].added_lines
    integer    Number of added lines
  diffs_files.[N].removed_lines
    integer    Number of deleted lines
  compare_timeout
    boolean    Timed out or not
  compare_same_ref
    boolean    Same or not
  conflict_files.[N].old_path
    string    Old file
  conflict_files.[N].new_path
    string    New file
  added_lines
    integer    Number of added lines
  removed_lines
    integer    Number of deleted lines
  commits_count
    integer    Number of commits
  diffs_count
    integer    Number of changed files
```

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
