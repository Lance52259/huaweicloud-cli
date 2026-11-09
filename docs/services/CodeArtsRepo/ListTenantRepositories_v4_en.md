# ListTenantRepositories

This API is used to query the list of all repositories that occupy resources under a tenant.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/tenant/repositories`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --created_after
    optional    string    query    **Definition**:
    Filter the repositories created after this specified time.
  --created_before
    optional    string    query    **Definition**:
    Filter the repositories created before this specified time.
  --limit
    optional    integer    query    **Definition**
    Number of returned records.
  --locked
    optional    boolean    query    **Definition**
    Locked or not.
    **Constraints**
    If this parameter is not transferred, all data is queried.
    **Range**
    - **true**: locked repository.
    - **false**: unlocked repository.
  --member_number
    optional    integer    query    **Definition**:
    Number of members
  --offset
    optional    integer    query    **Definition**
    Offset, which starts from 0.
  --owner
    optional    string    query    **Definition**:
    Repository owner
    **Value range**:
    1 to 128 characters.
  --repository_name
    optional    string    query    **Definition**:
    Repository name
    **Value range**:
    1 to 128 characters.
  --sort
    optional    string    query    **Definition**:
    Sorting order of the result set
    **Constraints**:
    This parameter is used together with **sort_field**.
     **Value range**:
    - asc: The value is returned in ascending order.
    - desc: The value is returned in descending order.
  --sort_field
    optional    string    query    **Definition**:
    Sorting field
    - owner: repository owner
    - capacity: used space
    - status: repository status
    - create_time: creation time
    - member_number: number of members
    - repository_name: repository name
  --status
    optional    integer    query    **Definition**:
    Repository status
    **Value range**:
    - 0: normal
    - 3: frozen
    - 4: closed
    - 5: clearing
    - 7: deleting
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo ListTenantRepositories/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ListTenantRepositories/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "created_after": "value",
    "created_before": "value",
    "limit": 1,
    "locked": true,
    "member_number": 1,
    "offset": 1,
    "owner": "value",
    "repository_name": "value",
    "sort": "value",
    "sort_field": "value",
    "status": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo ListTenantRepositories/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].owner
    string    **Definition**:
    Repository owner
    **Value range**:
    1 to 128 characters.
  [N].capacity
    number    **Definition**:
    Repository capacity (MB, 2 decimal places)
    **Value range**:
    N/A
  [N].status
    integer    **Definition**:
    Repository status
    **Value range**:
    - 0: normal
    - 3: frozen
    - 4: closed
    - 5: clearing
    - 7: deleting
  [N].moderation_result
    boolean    **Definition**:
    Content approving result
    **Value range**:
    true: approved
    false: rejected
  [N].create_time
    string    **Definition**:
    Creation time
    **Value range**:
    N/A
  [N].member_number
    integer    **Definition**:
    Number of members
    **Value range**:
    N/A
  [N].repository_id
    integer    **Definition**:
    Repository ID
    **Value range**:
    N/A
  [N].repository_name
    string    **Definition**:
    Repository name
    **Value range**:
    N/A
  [N].project_name
    string    **Definition**:
    Project name
    **Value range**:
    N/A
  [N].project_id
    string    **Definition**:
    Project ID
    **Value range**:
    N/A
  [N].locked
    boolean    **Definition**
    Locked or not.
    **Range**
    - **true**: yes.
    - **false**: no.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "capacity": 0.04,
    "create_time": "2025-09-23T16:05:39+08:00",
    "member_number": 22,
    "moderation_result": true,
    "owner": "CodeHub_beta_test",
    "project_id": "c1f7364751e0406b8d9a46f492cba662",
    "project_name": "lh_test",
    "repository_id": 2112046425,
    "repository_name": "ddddddddd",
    "status": 0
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
  "error_code": "DEV-23-50804",
  "error_msg": "Insufficient permissions. Apply for the required permissions and try again."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
