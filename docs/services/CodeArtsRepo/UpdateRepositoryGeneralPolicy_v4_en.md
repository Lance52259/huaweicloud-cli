# UpdateRepositoryGeneralPolicy

This API is used to modify the general policies of a repository.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `PUT /v4/repositories/{{repository_id}}/general-policy`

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
  --branch_name_regex
    optional    string    body    **Definition:**
    Branch name rule.
    **Constraints:**
    N/A.
    **Value range:**
    N/A.
    **Default value:**
    N/A.
  --create_branch_whitelist_user_ids
    optional    string    body    **Definition:**
    A whitelist of developers who have the permission to create branches. Separate their IDs using commas (,).
  --disable_fork
    optional    boolean    body    **Definition:**
    Whether to forbid to fork this repository.
    **Constraints:**
    N/A.
    **Value range:**
    - **true**: Yes.
    - **false**: No.
    **Default value:**
    N/A.
  --forbidden_developer_create_branch
    optional    boolean    body    **Definition:**
    Whether to forbid developers to create branches.
    **Constraints:**
    N/A.
    **Value range:**
    - **true**: Yes.
    - **false**: No.
  --generate_pre_merge_ref
    optional    boolean    body    **Definition:**
    Whether to pre-merge MRs.
    **Constraints:**
    N/A.
    **Value range:**
    - **true**: Yes.
    - **false**: No.
    **Default value:**
    N/A.
  --repo_encryption_enabled
    optional    boolean    body    **Definition**
    Whether to enable repository encryption.
    **Constraints**
    N/A
    **Range**
    - **true**: Enable repository encryption.
    - **false**: Disable repository encryption.
  --tag_name_regex
    optional    string    body    **Definition:**
    Tag name rule.
    **Constraints:**
    N/A.
    **Value range:**
    N/A.
    **Default value:**
    N/A.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo UpdateRepositoryGeneralPolicy/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo UpdateRepositoryGeneralPolicy/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "branch_name_regex": "string",
    "create_branch_whitelist_user_ids": "string",
    "disable_fork": true,
    "forbidden_developer_create_branch": true,
    "generate_pre_merge_ref": true,
    "repo_encryption_enabled": true,
    "tag_name_regex": "string"
  },
  "path": {
    "repository_id": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo UpdateRepositoryGeneralPolicy/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  disable_fork
    boolean    **Definition:**
    Whether to forbid to fork this repository.
    **Constraints:**
    N/A.
    **Value range:**
    - **true**: Yes.
    - **false**: No.
    **Default value:**
    N/A.
  generate_pre_merge_ref
    boolean    **Definition:**
    Whether to pre-merge MRs.
    **Constraints:**
    N/A.
    **Value range:**
    - **true**: Pre-merge MRs are not allowed.
    - **false**: Pre-merge MRs are allowed.
    **Default value:**
    N/A.
  branch_name_regex
    string    **Definition:**
    Branch name rule.
    **Constraints:**
    N/A.
    **Value range:**
    N/A.
    **Default value:**
    N/A.
  tag_name_regex
    string    **Definition:**
    Tag name rule.
    **Constraints:**
    N/A.
    **Value range:**
    N/A.
    **Default value:**
    N/A.
  forbidden_developer_create_branch
    boolean    **Definition:**
    Whether to forbid developers to create branches.
    **Constraints:**
    N/A.
    **Value range:**
    - **true**: Yes.
    - **false**: No.
  create_branch_whitelist_users.[N].id
    string    **Definition:**
    Primary key ID.
  create_branch_whitelist_users.[N].user_id
    string    **Definition:**
    User ID.
  create_branch_whitelist_users.[N].user_name
    string    **Definition:**
    Username.
  create_branch_whitelist_users.[N].nick_name
    string    **Definition:**
    Alias.
    **Constraints:**
    N/A.
    **Value range:**
    N/A.
    **Default value:**
    N/A.
  create_branch_whitelist_users.[N].tenant_name
    string    **Definition:**
    Tenant name.
    **Constraints:**
    N/A.
    **Value range:**
    N/A.
    **Default value:**
    N/A.
  repo_encryption_enabled
    boolean    **Definition**
    Whether to enable repository encryption.
    **Constraints**
    N/A
    **Range**
    - **true**: Enable repository encryption.
    - **false**: Disable repository encryption.
  repo_encryption_status.id
    integer    **Definition**
    ID of the repository encryption status.
    **Range**
    N/A
  repo_encryption_status.status
    string    **Definition**
    Repository encryption status.
    **Range**
    - **encrypting**: The repository is being encrypted.
    - **encrypted**: The repository is encrypted.
    - **decrypting**: The repository is being decrypted.
    - **decrypted**: The repository is decrypted.
    **Default Value**
    N/A
  repo_encryption_status.last_encryption_at
    string    **Definition**
    Last encryption time.
    **Range**
    N/A
  repo_encryption_status.last_decryption_at
    string    **Definition**
    Last decryption time.
    **Range**
    N/A
  repo_encryption_status.is_consistent
    boolean    **Definition**
    Whether to enable repository encryption.
    **Constraints**
    N/A
    **Range**
    - **true**: Enable repository encryption.
    - **false**: Disable repository encryption.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "branch_name_regex": "^[0-9]*$",
  "create_branch_whitelist_users": [
    {
      "id": "198,",
      "nick_name": "test_01",
      "tenant_name": "test",
      "user_id": "9458,",
      "user_name": "test_01"
    },
    {
      "id": "198,",
      "nick_name": "test_02",
      "tenant_name": "t",
      "user_id": "1234,",
      "user_name": "test_02"
    }
  ],
  "disable_fork": true,
  "forbidden_developer_create_branch": true,
  "generate_pre_merge_ref": true,
  "tag_name_regex": "^[0-9]*$"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
