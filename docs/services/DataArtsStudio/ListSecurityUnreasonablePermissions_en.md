# ListSecurityUnreasonablePermissions

This API is used to query improper permission configurations.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v1/{{project_id}}/security/diagnose/unreasonable-permissions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    workspace message
  --diagnose_id
    required    string    query    Diagnosis task ID, which can be obtained through the diagnosis result API of the data permission control module
  --datasource_type
    optional    string    query    Data source type
    * Hive
    * GaussDB(DWS)
    * [DLI](tag:nohcs)
  --limit
    optional    integer    query    limit
  --offset
    optional    integer    query    offset
  --user_name
    optional    string    query    Username
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ListSecurityUnreasonablePermissions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ListSecurityUnreasonablePermissions --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "datasource_type": "value",
    "diagnose_id": "value",
    "limit": 1,
    "offset": 1,
    "user_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ListSecurityUnreasonablePermissions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of improper permission configurations
  unreasonable_permissions.[N].id
    string    Permission configuration ID
  unreasonable_permissions.[N].task_id
    string    Diagnosis task ID
  unreasonable_permissions.[N].user_name
    string    Username
  unreasonable_permissions.[N].permission_type
    string    Permission type
  unreasonable_permissions.[N].permission_action
    string    Permission action
  unreasonable_permissions.[N].permission_source
    string    Permission source
  unreasonable_permissions.[N].datasource_type
    string    Data source type
  unreasonable_permissions.[N].cluster_name
    string    Cluster name
  unreasonable_permissions.[N].database
    string    Database name
  unreasonable_permissions.[N].schema
    string    Schema name
  unreasonable_permissions.[N].table
    string    Table name
  unreasonable_permissions.[N].remark
    string    Remarks
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "total": 1,
  "unreasonable_permissions": [
    {
      "cluster_name": "mrs_3x_autotest_do_not_del",
      "database": "default",
      "datasource_type": "HIVE",
      "id": "0d524dab271b4050be7da83eb9d0af85",
      "permission_action": "DROP",
      "permission_source": "Level-2 permissions",
      "permission_type": "ALLOW",
      "remark": "Other roles except admin are not advised to have the DROP permission.",
      "schema": null,
      "table": "allfuhe",
      "task_id": "6f28400297cc4402adfb13ce7533f996",
      "user_name": "user1"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
