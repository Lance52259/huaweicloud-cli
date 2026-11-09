# ListRepositoryCommitRules

This API is used to view repository commit rules.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/commit-rules`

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

## Output

Successful response (HTTP 200) fields:

```text
  [N].id
    integer    **Definition:**
    Primary key ID.
    **Value range:**
    N/A.
  [N].repository_id
    integer    **Definition:**
    Repository ID.
    **Value range:**
    N/A.
  [N].commit_message_regex
    string    **Definition:**
    Commit message match.
  [N].commit_message_negative_regex
    string    **Definition:**
    Commit message negative match.
  [N].prohibited_file_name_regex
    string    **Definition:**
    File name that cannot be submitted.
  [N].author_email_regex
    string    **Definition:**
    Committer's email address.
  [N].max_file_size
    integer    **Definition:**
    Maximum size of a single file, in MB.
  [N].allowed_max_file_size
    integer    **Definition:**
    Maximum size of a single file, in MB.
  [N].effective_date
    string    **Definition:**
    Rule effective time.
  [N].binary_gate_enabled
    boolean    **Definition:**
    Whether to forbid new binary files (invalid for privileged users).
    **Constraints:**
    N/A.
    **Value range:**
    - **true**: Binary files cannot be added.
    - **false**: Binary files can be added.
  [N].privileged_users.[N].id
    integer    **Definition:**
    User ID.
    **Constraints:**
    N/A.
  [N].privileged_users.[N].name
    string    **Definition:**
    Username.
    **Constraints:**
    N/A.
  [N].privileged_users.[N].username
    string    **Definition:**
    Username.
    **Constraints:**
    N/A.
  [N].privileged_users.[N].state
    string    **Definition**:
    User status
    **Value range**:
    - active: activated
    - blocked: disabled
  [N].privileged_users.[N].service_license_status
    integer    **Definition:**
    Service-level permission status. **0**: Disabled; **1**: Enabled.
    **Constraints:**
    N/A.
  [N].privileged_users.[N].name_cn
    string    **Definition:**
    Username in Chinese.
    **Constraints:**
    N/A.
  [N].privileged_users.[N].nick_name
    string    **Definition:**
    User alias.
    **Constraints:**
    N/A.
  [N].privileged_users.[N].tenant_name
    string    **Definition:**
    Tenant name.
    **Constraints:**
    N/A.
  [N].allowed_modify_binary
    boolean    **Definition:**
    Whether to allow changes to binary files (privileged users excepted).
    **Constraints:**
    N/A.
    **Value range:**
    - **true**: Binary files can be modified.
    - **false**: Binary files cannot be modified.
  [N].allowed_binary_file_name_regex
    string    **Definition:**
    Binary file whitelist (that can be imported to the database).
  [N].author_regex
    string    **Definition:**
    Committer.
  [N].updated_at
    string    **Definition:**
    Update time.
  [N].name
    string    **Definition:**
    Rule name.
    **Constraints:**
    N/A.
    **Value range:**
    N/A.
    **Default value:**
    N/A.
  [N].branch_name
    string    **Definition:**
    Branch rule.
    **Constraints:**
    N/A.
    **Value range:**
    N/A.
    **Default value:**
    N/A.
  [N].created_at
    string    **Definition:**
    Creation time.
    **Constraints:**
    N/A.
    **Value range:**
    N/A.
    **Default value:**
    N/A.
  [N].skip_rule_check
    boolean    **Definition**:
    Rule detection is skipped.
    **Constraints**:
    This parameter is available only for the CR repository.
  [N].skip_rule_end_date
    string    **Definition**:
    Expiration time of rule skipping, for example, 2025-8-19.
    **Constraints**:
    This parameter is available only for the CR repository.
```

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
