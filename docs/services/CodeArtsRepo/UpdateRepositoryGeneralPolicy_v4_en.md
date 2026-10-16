# UpdateRepositoryGeneralPolicy

This API is used to modify the general policies of a repository.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `PUT /v4/repositories/{{repository_id}}/general-policy`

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

1. Run `hcloud CodeArtsRepo UpdateRepositoryGeneralPolicy/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo UpdateRepositoryGeneralPolicy/v4 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "branch_name_regex": "value",
    "create_branch_whitelist_user_ids": "value",
    "disable_fork": true,
    "forbidden_developer_create_branch": true,
    "generate_pre_merge_ref": true,
    "repo_encryption_enabled": true,
    "tag_name_regex": "value"
  },
  "path": {
    "repository_id": 1
  }
}
```

```bash
hcloud CodeArtsRepo UpdateRepositoryGeneralPolicy/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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
