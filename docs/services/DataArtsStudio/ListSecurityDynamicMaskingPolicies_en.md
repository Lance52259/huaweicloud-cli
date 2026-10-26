# ListSecurityDynamicMaskingPolicies

This API is used to query dynamic data masking policies.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v1/{{project_id}}/security/masking/dynamic/policies`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    workspace message
  --cluster_name
    optional    string    query    cluster name
  --database_name
    optional    string    query    database name
  --limit
    optional    integer    query    limit
  --name
    optional    string    query    Name of a dynamic masking policy
  --offset
    optional    integer    query    offset
  --order_by
    optional    string    query    Sorting parameter, for example, **UPDATE_TIME**
  --order_by_asc
    optional    boolean    query    Whether to sort results in ascending order. This parameter is valid only when the sorting parameter is specified.
  --table_name
    optional    string    query    table name
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ListSecurityDynamicMaskingPolicies --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ListSecurityDynamicMaskingPolicies --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cluster_name": "value",
    "database_name": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "order_by": "value",
    "order_by_asc": true,
    "table_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ListSecurityDynamicMaskingPolicies --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of dynamic data masking policies
  policies.[N].id
    string    ID of a dynamic masking policy
  policies.[N].name
    string    Name of a dynamic masking policy. The value must start with a letter and can contain 2 to 64 characters, including letters, digits, and underscores (_).
  policies.[N].datasource_type
    string    Data source type
    - Hive
    - GaussDB(DWS)
    - [DLI](tag:nohcs)
  policies.[N].cluster_id
    string    Cluster ID. You can obtain the cluster ID on the cluster management page. [When the data source type is DLI, set this parameter to **DLI**](tag:nohcs).
  policies.[N].cluster_name
    string    Cluster name. You can obtain the cluster name on the cluster management page. [When the data source type is DLI, set this parameter to **DLI**](tag:nohcs).
  policies.[N].database_name
    string    Database name. For details about how to obtain it, see [Obtaining Tables in the Data Source](getDataTables.html).
  policies.[N].table_name
    string    Table name. For details about how to obtain it, see [Obtaining Tables in the Data Source](getDataTables.html).
  policies.[N].user_groups
    string    List of user groups. User group names are separated by commas (,). This parameter is optional, but either this parameter or **users** must be set. An example value is "userGroup1,userGroup2".
  policies.[N].users
    string    List of users. Usernames are separated by commas (,). This parameter is optional, but either this parameter or **user_groups** must be set. An example value is "user1,user2".
  policies.[N].sync_status
    string    Synchronization status.
    - **UNKNOWN**: unknown status
    - **NOT_SYNC**: unsynchronized
    - **SYNCING**: synchronizing
    - **SYNC_SUCCESS**: synchronized successfully
    - **SYNC_FAIL**: synchronization failed
    - **SYNC_PARTIAL_FAIL**: synchronization partially failed
    - **DELETE_FAIL**: deletion failed
    - **DELETING**: deleting
    - **UPDATING**: updating
    - **DATA_UPDATED**: data updated
  policies.[N].sync_time
    integer    Policy synchronization time
  policies.[N].sync_msg
    string    Policy synchronization log
  policies.[N].create_time
    integer    Time when the policy was created
  policies.[N].create_user
    string    User who created the policy
  policies.[N].update_time
    integer    Policy update time
  policies.[N].update_user
    string    User who updated the policy
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "policies": [
    {
      "cluster_id": "ec26b187-626a-4e89-bd1f-6824fbcfb2b6",
      "cluster_name": "mrs_noauth_autotest_do_not_del",
      "create_time": 1715671906000,
      "create_user": "ei_dayu_xxxx_01",
      "database_name": "dls_property",
      "datasource_type": "HIVE",
      "id": "fa0adf4b660fe1a61abc7f990974537e",
      "name": "test100",
      "sync_msg": "",
      "sync_status": "NOT_SYNC",
      "sync_time": 1715756630000,
      "table_name": "test100",
      "update_time": 1715915649000,
      "update_user": "ei_dayu_xxxx_01",
      "user_groups": "yrc,fanxianggen_test",
      "users": "autotest_tics,cdos_test"
    }
  ],
  "total": 1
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
