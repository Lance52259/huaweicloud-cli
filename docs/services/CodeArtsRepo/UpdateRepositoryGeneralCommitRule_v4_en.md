# UpdateRepositoryGeneralCommitRule

This API is used to modify the general commit rules of a repository.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `PUT /v4/repositories/{{repository_id}}/general-commit-rule`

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo UpdateRepositoryGeneralCommitRule/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo UpdateRepositoryGeneralCommitRule/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo UpdateRepositoryGeneralCommitRule/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  reject_unsigned_commits
    boolean    **Definition:**
    Whether to reject non-signed-off-by commits.
    **Constraints:**
    N/A.
    **Value range:**
    - **true**: Yes.
    - **false**: No.
    **Default value:**
    N/A.
  reject_not_signed_by_gpg
    boolean    **Definition:**
    Whether to reject commits not signed by GPG.
    **Constraints:**
    N/A.
    **Value range:**
    - **true**: Yes.
    - **false**: No.
    **Default value:**
    N/A.
  deny_delete_tag
    boolean    **Definition:**
    Whether tags can be deleted.
    **Constraints:**
    N/A.
    **Value range:**
    - **true**: Tags cannot be deleted.
    - **false**: Tags can be deleted.
    **Default value:**
    N/A.
  prevent_secrets
    boolean    **Definition:**
    Whether to prevent committing secrets.
    **Constraints:**
    N/A.
    **Value range:**
    - **true**: Yes.
    - **false**: No.
    **Default value:**
    N/A.
  deny_force_push
    boolean    **Definition:**
    Whether to disable forcible push.
    **Constraints:**
    N/A.
    **Value range:**
    - **true**: Yes.
    - **false**: No.
    **Default value:**
    N/A.
```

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
