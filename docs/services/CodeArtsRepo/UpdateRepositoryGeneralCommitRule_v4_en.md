# UpdateRepositoryGeneralCommitRule

This API is used to modify the general commit rules of a repository.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `PUT /v4/repositories/{{repository_id}}/general-commit-rule`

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
  --deny_delete_tag
    optional    boolean    body    **Definition**:
    Whether tags can be deleted.
    **Constraints**:
    N/A
    **Value range**:
    - true: Tags cannot be deleted.
    - false: Tags can be deleted.
    **Default value**:
    N/A
  --deny_force_push
    optional    boolean    body    **Definition**:
    Whether to disable force push.
    **Constraints**:
    N/A
    **Value range**:
    - true: Force push is disabled.
    - false: Force push is allowed.
    **Default value**:
    N/A
  --prevent_secrets
    optional    boolean    body    **Definition**:
    Whether to prevent committing secrets.
    **Constraints**:
    N/A
    **Value range**:
    - true: The submission of confidential files is blocked.
    - false: The submission of confidential files is allowed.
    **Default value**:
    N/A
  --reject_not_signed_by_gpg
    optional    boolean    body    **Definition**:
    Whether to reject commits not signed by GPG.
    **Constraints**:
    N/A
    **Value range**:
    - true: yes
    - false: no
    **Default value**:
    N/A
  --reject_unsigned_commits
    optional    boolean    body    **Definition**:
    Whether to reject non-signed-off-by commits.
    **Constraints**:
    N/A
    **Value range**:
    - true: yes
    - false: no
    **Default value**:
    N/A
```

## Examples

1. Run `hcloud CodeArtsRepo UpdateRepositoryGeneralCommitRule/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo UpdateRepositoryGeneralCommitRule/v4 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "deny_delete_tag": true,
    "deny_force_push": true,
    "prevent_secrets": true,
    "reject_not_signed_by_gpg": true,
    "reject_unsigned_commits": true
  },
  "path": {
    "repository_id": 1
  }
}
```

```bash
hcloud CodeArtsRepo UpdateRepositoryGeneralCommitRule/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "deny_delete_tag": true,
  "deny_force_push": true,
  "prevent_secrets": true,
  "reject_not_signed_by_gpg": true,
  "reject_unsigned_commits": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
