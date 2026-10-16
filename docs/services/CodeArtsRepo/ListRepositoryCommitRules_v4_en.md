# ListRepositoryCommitRules

This API is used to view repository commit rules.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/commit-rules`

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
```

## Examples

```bash
hcloud CodeArtsRepo ListRepositoryCommitRules/v4 --cli-profile=profileName --repository_id=1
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
    "allowed_binary_file_name_regex": "test",
    "allowed_max_file_size": 300,
    "allowed_modify_binary": true,
    "author_email_regex": "test",
    "author_regex": "test",
    "binary_gate_enabled": true,
    "branch_name": "2",
    "commit_message_negative_regex": "test",
    "commit_message_regex": "test",
    "created_at": "2025-06-20T17:37:55+08:00",
    "effective_date": "2025-01-14T20:13:56+08:00",
    "id": 169352,
    "max_file_size": 50,
    "name": "2",
    "privileged_users": [
      {
        "id": 9124,
        "name": "test_user",
        "name_cn": "test_user",
        "nick_name": "beta_dv",
        "service_license_status": null,
        "state": "active",
        "tenant_name": "test_tenant",
        "username": "test_user"
      }
    ],
    "prohibited_file_name_regex": "test",
    "repository_id": 2112035798,
    "updated_at": "2025-06-20T17:37:55+08:00"
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
