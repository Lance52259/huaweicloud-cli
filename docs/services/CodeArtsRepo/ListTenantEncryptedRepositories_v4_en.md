# ListTenantEncryptedRepositories

This API is used to obtain the list of encrypted repositories of the current tenant.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/tenants/{{tenant_id}}/repo-encryption/repositories`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --tenant_id
    required    string    path    **Definition**
    Tenant ID.
  --limit
    optional    integer    query    **Definition**
    Number of returned records.
  --offset
    optional    integer    query    **Definition**
    Offset, which starts from 0.
  --order_by
    optional    string    query    **Definition**:
    Sorting field. **repoName**: repository name; **ownerName**: repository owner name. If **repoName** and **ownerName** are not transferred, sorting is not performed.
  --sort
    optional    string    query    **Definition**
    Sorting order. asc: ascending. desc: descending
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo ListTenantEncryptedRepositories/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ListTenantEncryptedRepositories/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "tenant_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "order_by": "value",
    "sort": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo ListTenantEncryptedRepositories/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  [N].repo_id
    integer    **Definition**
    Code repository ID.
  [N].repo_name
    string    **Definition**
    Code repository name.
    **Range**
    The value must contain 1 to 1,000 characters.
  [N].full_path
    string    **Definition**
    Full path of the code repository.
    **Range**
    The value must contain 1 to 1,000 characters.
  [N].project_id
    string    **Definition**
    Project ID.
    **Range**
    The value must contain 1 to 1,000 characters.
  [N].project_name
    string    **Definition**
    Project name.
    **Range**
    The value must contain 1 to 1,000 characters.
  [N].owner_id
    integer    **Definition**
    ID of the code repository owner.
  [N].owner_iam_id
    string    **Definition**
    IAM ID of the code repository owner.
    **Range**
    The value must contain 1 to 1,000 characters.
  [N].owner_tenant_name
    string    **Definition**
    Tenant ID of the code repository owner.
    **Range**
    The value must contain 1 to 1,000 characters.
  [N].owner_nick_name
    string    **Definition**
    Alias of the code repository owner.
    **Range**
    The value must contain 1 to 1,000 characters.
  [N].owner_name
    string    **Definition**
    Name of the code repository owner.
    **Range**
    The value must contain 1 to 1,000 characters.
```

## Output Examples

### Successful response example (HTTP 202)

```json
[
  {
    "full_path": "WorkspaceSecCP",
    "owner_iam_id": null,
    "owner_id": 9124,
    "owner_name": "CodeHub_beta_dev",
    "owner_nick_name": "dev",
    "owner_tenant_name": "devcloud_codehub_l00314597_01",
    "project_id": "80ffa3ec7a6d4ba9ba33aaddce828d26",
    "project_name": "sec_cz_test",
    "repo_id": 2112117302,
    "repo_name": "WorkspaceSecCP"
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
