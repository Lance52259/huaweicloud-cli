# ListSecurityMemberPermissionsByUserId

This API is used to query the permission list of a specified user.

Permission requirements: dayu_admin / te_admin / data security administrator can query permissions of any user; common users can only query their own permissions.


- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v1/{{project_id}}/security/member-permission/query/{{user_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    workspace message
  --user_id
    required    string    path    IAM user ID
  --account_type
    optional    string    query    Permission account type
    * SELF_ACCOUNT Personal account permission
    * WORKSPACE_ACCOUNT Workspace scheduling account permission
  --database_name
    optional    string    query    Database name
  --datasource_type
    optional    string    query    Data source type
    * Hive
    * GaussDB(DWS)
    * [DLI](tag:nohcs)
  --end_expire_time
    optional    integer    query    Expiration time end timestamp, in milliseconds.
  --expire_status
    optional    string    query    Permission status: REVOKE_FAILED, TO_BE_REVOKE, INACTIVE, PERMANENTLY_ACTIVE, ACTIVE, EXPIRE_SOON
  --limit
    optional    integer    query    limit
  --offset
    optional    integer    query    offset
  --order_by
    optional    string    query    Sort parameter, EXPIRE_TIME
  --order_by_asc
    optional    boolean    query    Ascending/descending order. true for ascending, false for descending
  --schema_name
    optional    string    query    Schema name, fuzzy match
  --start_expire_time
    optional    integer    query    Expiration time start timestamp, in milliseconds.
  --table_name
    optional    string    query    Table name
  --user_name
    optional    string    query    Username
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ListSecurityMemberPermissionsByUserId --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ListSecurityMemberPermissionsByUserId --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value",
    "user_id": "value"
  },
  "query": {
    "account_type": "value",
    "database_name": "value",
    "datasource_type": "value",
    "end_expire_time": 1,
    "expire_status": "value",
    "limit": 1,
    "offset": 1,
    "order_by": "value",
    "order_by_asc": true,
    "schema_name": "value",
    "start_expire_time": 1,
    "table_name": "value",
    "user_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ListSecurityMemberPermissionsByUserId --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of permissions
  result.[N].cluster_id
    string    Cluster ID
  result.[N].cluster_name
    string    Cluster name
  result.[N].column_name
    string    Column name
  result.[N].database_name
    string    Database name
  result.[N].datasource_type
    string    Data source type
    * Hive
    * GaussDB(DWS)
    * [DLI](tag:nohcs)
  result.[N].expire_msg
    string    Expiration message
  result.[N].expire_status
    string    Permission status: REVOKE_FAILED, TO_BE_REVOKE, INACTIVE, PERMANENTLY_ACTIVE, ACTIVE, EXPIRE_SOON
  result.[N].expire_time
    integer    Expiration time
  result.[N].id
    string    Permission ID
  result.[N].instance_id
    string    Instance ID
  result.[N].member_id
    string    Member ID
  result.[N].member_name
    string    Member name
  result.[N].permission_action
    string    Permission type: ALL, SELECT, UPDATE, CREATE, DROP, ALTER, INDEX, LOCK, READ, WRITE
  result.[N].permission_action_code
    integer    Permission bitmap
  result.[N].project_id
    string    Project ID
  result.[N].row_level_security
    string    Row-level security expression
  result.[N].row_level_security_desc
    string    Row-level security description
  result.[N].renewal_status
    string    Renewal order status. Options:
    * ORDER_WAITING_APPROVE: order pending approval
    * NO_ORDER: no order
    * ORDER_REJECT: order rejected
  result.[N].schema_name
    string    Schema name
  result.[N].table_name
    string    Table name
  result.[N].workspace_id
    string    Workspace ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": [
    {
      "cluster_id": "123456",
      "cluster_name": "mrs_noauth_autotest_do_not_del",
      "column_name": "*",
      "database_name": "dls",
      "datasource_type": "HIVE",
      "expire_msg": "MRS ranger connection does not exist. Please go to the management center to create a MRS ranger connection for the cluster: [mrs_noauth_autotest_do_not_del].",
      "expire_status": "ACTIVE",
      "expire_time": 1762099200000,
      "id": "00279a40593d411abd2fdfdc1a4d3480",
      "instance_id": "dd97167b873d4a79b2aad54d4370a3bc",
      "member_id": "0833a573fe80d5401f6dc010a775569a",
      "member_name": "ei_member",
      "permission_action": "SELECT",
      "permission_action_code": 2,
      "project_id": "0833a5737480d53b2f25c010dc1a7b88",
      "renewal_status": "ORDER_WAITING_APPROVE",
      "row_level_security": null,
      "row_level_security_desc": null,
      "schema_name": "",
      "table_name": "aa11111",
      "workspace_id": "4f6186e2483245bf87a3b8a907ad5595"
    }
  ],
  "total": 227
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
