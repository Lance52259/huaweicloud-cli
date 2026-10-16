# ShowFile

This API is used to view file attributes and content.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/repository/file`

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
  --file_path
    required    string    query    **Definition**
    File path.
    **Range**
    1–10,000 characters.
  --ref
    optional    string    query    **Definition**
    Reference, which can be a branch name, label name, or commit ID. If this parameter is not transferred, the default branch is used.
    **Range**
    1–2,000 characters.
```

## Examples

```bash
hcloud CodeArtsRepo ShowFile/v4 --cli-profile=profileName --repository_id=1 --file_path=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "blob_id": "****",
  "commit": {
    "author_email": "liujian@example.com",
    "author_name": "CodeHub_beta_dev",
    "authored_date": "2025-01-14T02:56:17Z",
    "committed_date": "2025-01-14T02:56:17Z",
    "committer_email": "****",
    "committer_name": "****",
    "gpg_nick_name": null,
    "gpg_primary_key_id": null,
    "gpg_tenant_name": null,
    "gpg_user_name": null,
    "id": "****",
    "message": "****",
    "name": null,
    "open_gpg_verified": null,
    "parent_ids": [
      "****"
    ],
    "verification_status": null
  },
  "content": "****",
  "content_sha256": "****",
  "encoding": "base64",
  "file_type": "text/plain; charset=utf-8",
  "is_limited": false,
  "last_commit_id": "****",
  "name": "README.md",
  "nick_name": "****",
  "path": "README.md",
  "ref": "main",
  "size": 52,
  "tenant_name": "****",
  "user_name": "****"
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
