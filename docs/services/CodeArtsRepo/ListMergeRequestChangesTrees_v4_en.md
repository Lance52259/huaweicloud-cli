# ListMergeRequestChangesTrees

This API is used to obtain the file change list tree of a merge request.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/merge-requests/{{merge_request_iid}}/changes-trees`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud CodeArtsRepo ListMergeRequestChangesTrees/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ListMergeRequestChangesTrees/v4 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud CodeArtsRepo ListMergeRequestChangesTrees/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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
