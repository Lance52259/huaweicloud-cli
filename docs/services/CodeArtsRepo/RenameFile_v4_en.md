# RenameFile

This API is used to rename a file.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `PUT /v4/repositories/{{repository_id}}/repository/rename-file`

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
    required    string    body    **Definition**:
    Branch name
    **Value range**:
    N/A
  --commit_message
    required    string    body    **Definition**:
    Commit message
    **Value range**:
    N/A
  --file_path
    required    string    body    **Definition**:
    File path
    **Value range**:
    N/A
  --previous_path
    required    string    body    **Definition**:
    Address before renaming
    **Value range**:
    N/A
  --author_email
    optional    string    body    **Definition**:
    Author email
    **Value range**:
    N/A
  --author_name
    optional    string    body    **Definition**:
    Author name
    **Value range**:
    N/A
  --content
    optional    string    body    **Definition**:
    File content (cannot be empty if the infer_content is also empty)
    **Value range**:
    N/A
  --encoding
    optional    string    body    **Definition**:
    Encoding format
    **Value range**:
    - text.
    - Base64.
  --infer_content
    optional    boolean    body    **Definition**:
    Whether to migrate the content (cannot be empty if the content field is also empty)
    **Value range**:
    N/A
  --last_commit_id
    optional    string    body    **Definition**:
    Last known file commit ID
    **Value range**:
    N/A
  --start_branch
    optional    string    body    **Definition**:
    Push to other branches based on the branch name
    **Value range**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo RenameFile/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo RenameFile/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "author_email": "string",
    "author_name": "string",
    "branch_name": "string",
    "commit_message": "string",
    "content": "string",
    "encoding": "string",
    "file_path": "string",
    "infer_content": true,
    "last_commit_id": "string",
    "previous_path": "string",
    "start_branch": "string"
  },
  "path": {
    "repository_id": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo RenameFile/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  file_path
    string    File path
  branch
    string    Branch name
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "branch": "master",
  "file_path": "123"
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
