# ListLogsTree

This API is used to view the file tree.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/repository/logs-tree`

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
  --limit
    optional    integer    query    **Definition**
    Number of returned records.
  --offset
    optional    integer    query    **Definition**
    Offset, which starts from 0.
  --ref
    optional    string    query    **Definition**
    Reference, which can be a branch name, label name, or commit ID. If this parameter is not transferred, the default branch is used.
    **Range**
    1–2,000 characters.
```

## Examples

1. Run `hcloud CodeArtsRepo ListLogsTree/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ListLogsTree/v4 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "repository_id": 1
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "ref": "value"
  }
}
```

```bash
hcloud CodeArtsRepo ListLogsTree/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "blob_id": "****",
    "commit": {
      "author_email": "aan@example.com",
      "author_name": "****",
      "authored_date": "2024-10-29T03:02:10Z",
      "committed_date": "2024-10-29T03:02:10Z",
      "committer_email": "aa@example.com",
      "committer_name": "****",
      "gpg_nick_name": null,
      "gpg_primary_key_id": null,
      "gpg_tenant_name": null,
      "gpg_user_name": null,
      "id": "188680745edb3955***a6f9b110019c145955",
      "message": "rr",
      "name": null,
      "open_gpg_verified": null,
      "parent_ids": [
        "456ac4f94816****deec9a95a2faf33f199fc"
      ],
      "verification_status": null
    },
    "is_limited": false,
    "md5": "****",
    "name": "eer",
    "nick_name": "****",
    "path": "eer",
    "submodule_link": null,
    "submodule_url": null,
    "tenant_name": "****",
    "type": "tree",
    "user_name": "****"
  }
]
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
