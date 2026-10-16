# ListFileBlameLines

This API is used to obtain file tracing information.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/repository/blame`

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
  --sha
    required    string    query    **Definition**
    Branch name, tag name, or commit ID.
```

## Examples

```bash
hcloud CodeArtsRepo ListFileBlameLines/v4 --cli-profile=profileName --repository_id=1 --file_path=value --sha=value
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
    "avatar_url": "",
    "commit": {
      "author_email": "aa@example.com",
      "author_name": "adad",
      "authored_date": "2025-06-14T06:53:58Z",
      "committed_date": "2025-06-14T06:53:58Z",
      "committer_email": "aa@example.com",
      "committer_name": "adad",
      "description": "Commit message.",
      "gpg_nick_name": null,
      "gpg_primary_key_id": "87E44B5F42161434",
      "gpg_tenant_name": null,
      "gpg_user_name": null,
      "id": "92a2693452eea84d3c07850310a63028a82173d4",
      "message": "Update dad",
      "name": "email.com",
      "open_gpg_verified": true,
      "parent_ids": "[test01,test02]",
      "verification_status": 1
    },
    "lines": [
      {
        "content": "adad",
        "lineNO": 2
      },
      {
        "content": "dad2",
        "lineNO": 3
      }
    ],
    "nick_name": "aaa",
    "tenant_name": "aaaa",
    "user_name": "aaaaa"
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
