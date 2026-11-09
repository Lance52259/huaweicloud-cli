# ResolveMergeRequestConflicts

This API is used to resolve merge request conflicts online.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `PUT /v4/repositories/{{repository_id}}/merge-requests/{{merge_request_iid}}/resolve-conflicts`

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
  --commit_message
    required    string    body    **Definition**
    Commit message.
  --files.[N].new_path
    required    string    body    **Definition**
    New file path.
  --files.[N].old_path
    required    string    body    **Definition**
    Old file path.
  --files.[N].content
    optional    string    body    **Definition**
    File content and is required only when editing a conflict file online.
  --files.[N].sections
    optional    object    body    **Definition**
    Required only when selecting the option of accepting different branches.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo ResolveMergeRequestConflicts/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ResolveMergeRequestConflicts/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "commit_message": "string",
    "files": [
      {
        "content": "string",
        "new_path": "string",
        "old_path": "string",
        "sections": {}
      }
    ]
  },
  "path": {
    "merge_request_iid": 1,
    "repository_id": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo ResolveMergeRequestConflicts/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  message
    string    **Definition**
    Conflict resolution result.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "message": "success"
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
