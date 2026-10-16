# RenameFile

This API is used to rename a file.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `PUT /v4/repositories/{{repository_id}}/repository/rename-file`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud CodeArtsRepo RenameFile/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo RenameFile/v4 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "author_email": "value",
    "author_name": "value",
    "branch_name": "value",
    "commit_message": "value",
    "content": "value",
    "encoding": "value",
    "file_path": "value",
    "infer_content": true,
    "last_commit_id": "value",
    "previous_path": "value",
    "start_branch": "value"
  },
  "path": {
    "repository_id": 1
  }
}
```

```bash
hcloud CodeArtsRepo RenameFile/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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
