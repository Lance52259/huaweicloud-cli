# UpdateRepositoryCommitRule

This API is used to modify repository commit rules.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `PUT /v4/repositories/{{repository_id}}/commit-rules/{{commit_rule_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --commit_rule_id
    required    integer    path    **Definition**:
    Repository commit rule ID
    **Constraints**:
    N/A
    **Value range**:
    1-2147483647
    **Default value**:
    N/A
  --repository_id
    required    integer    path    **Definition**
    You can call the API used to [[query all repositories of the user](https://support.huaweicloud.com/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws)[[query all repositories of the user](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk)[[query all repositories of the user](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk_ch)[[query all repositories of the user](https://support.huaweicloud.com/eu/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_eu)[query project list](tag:hcs,hcs_sm) to query the project list to obtain the repository ID.
    **Constraints**
    N/A
    **Default Value**
    N/A
  --CommitRuleUpdateBodyDto
    required    object    body    -
  --branch_name
    required    string    body    **Definition**:
    Branch rule
    **Constraints**:
    Mandatory
    **Value range**:
    N/A
    **Default value**:
    N/A
  --name
    required    string    body    **Definition**:
    Rule name
    **Constraints**:
    Mandatory
    **Value range**:
    N/A
    **Default value**:
    N/A
  --allowed_binary_file_name_regex
    optional    string    body    **Definition**:
    Binary file whitelist (files that can be directly imported to the database)
    All pushed binary file names must match the regular expression, for example, (\.png|\.xls|\.xlsx|\.docx|\.doc)$.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --allowed_modify_binary
    optional    boolean    body    **Definition**:
    Allow changes to binary files (privileged users excepted)
    **Constraints**:
    N/A
    **Value range**:
    - true: The binary file can be modified.
    - false: The binary file cannot be modified.
    **Default value**:
    N/A
  --author_email_regex
    optional    string    body    **Definition**:
    Regular expression of the committer's email address.
    Regular expression matching must be performed for all committer's email addresses, for example, @my-company.com$. If this field is left blank, any committer email address is allowed.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --author_regex
    optional    string    body    **Definition**:
    Regular expression of the committer.
    Regular expression matching must be performed for the committer, for example, /([a-zA-Z]\d){7}/. If this field is left blank, any committer is allowed.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --binary_gate_enabled
    optional    boolean    body    **Definition**:
    Do not allow new binary files (privileged users excepted)
    **Constraints**:
    N/A
    **Value range**:
    - true: Binary files cannot be added.
    - false: Binary files can be added.
    **Default value**:
    N/A
  --commit_message_negative_regex
    optional    string    body    **Definition**:
    Commit message negative match
    Regular expression that every commit message must match, for example, \d+\..* Every file name that matches the regex provided in it, will be rejected. If this field is left blank, all messages can be committed.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --commit_message_regex
    optional    string    body    **Definition**:
    Commit message match
    Regular expression that every commit message must match, for example, \d+\..* Every commit message that matches the regex can be committed. If this field is left blank, all messages can be committed. For E2E code tracing, you can set this expression to require that the committed information must contain a work item number.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --effective_date
    optional    string    body    **Definition**:
    Rule effective time, for example, 2025-8-19.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --max_file_size
    optional    integer    body    **Definition**:
    Maximum size of a single file, in MB.
    If the size of a single file exceeds the specified value, the addition or update push will be rejected. Repo recommends max. 50 MB. The system supports max. 300 MB for each file.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    50
  --privileged_user_ids.[N]
    optional    array<integer>    body    **Definition**:
    Privileged user ID list (users who can directly push all binary files to the database)
    Only privileged users can push binary files.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --prohibited_file_name_regex
    optional    string    body    **Definition**:
    Regular expression of the file name that cannot be committed.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --skip_rule_check
    optional    boolean    body    **Definition**:
    Rule detection is skipped.
    **Constraints**:
    This parameter is available only for the CR repository.
    **Value range**:
    N/A
    **Default value**:
    N/A
  --skip_rule_end_date
    optional    string    body    **Definition**:
    Expiration time of rule skipping, for example, 2025-8-19 10:00:00.
    **Constraints**:
    This parameter is available only for the CR repository.
    **Value range**:
    N/A
    **Default value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo UpdateRepositoryCommitRule/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo UpdateRepositoryCommitRule/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "CommitRuleUpdateBodyDto": "value",
    "allowed_binary_file_name_regex": "value",
    "allowed_modify_binary": true,
    "author_email_regex": "value",
    "author_regex": "value",
    "binary_gate_enabled": true,
    "branch_name": "value",
    "commit_message_negative_regex": "value",
    "commit_message_regex": "value",
    "effective_date": "value",
    "max_file_size": 1,
    "name": "value",
    "privileged_user_ids": [
      {}
    ],
    "prohibited_file_name_regex": "value",
    "skip_rule_check": true,
    "skip_rule_end_date": "value"
  },
  "path": {
    "commit_rule_id": 1,
    "repository_id": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo UpdateRepositoryCommitRule/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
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
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
