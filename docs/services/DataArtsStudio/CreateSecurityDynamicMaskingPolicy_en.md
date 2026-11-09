# CreateSecurityDynamicMaskingPolicy

This API is used to create a dynamic data masking policy.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v1/{{project_id}}/security/masking/dynamic/policies`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    workspace message
  --cluster_id
    required    string    body    Cluster ID. You can obtain the cluster ID on the cluster management page. [When the data source type is DLI, set this parameter to **DLI**](tag:nohcs).
  --cluster_name
    required    string    body    Cluster name. You can obtain the cluster name on the cluster management page. [When the data source type is DLI, set this parameter to **DLI**](tag:nohcs).
  --conn_id
    required    string    body    Data connection ID. For details about how to obtain it, see [Querying a Data Connection List](ListDataconnections.html).
  --conn_name
    required    string    body    Data connection name. For details about how to obtain it, see [Querying a Data Connection List](ListDataconnections.html).
  --database_name
    required    string    body    Database name. For details about how to obtain it, see [Obtaining Tables in the Data Source](getDataTables.html).
  --datasource_type
    required    string    body    Data source type
    - Hive
    - GaussDB(DWS)
    - [DLI](tag:nohcs)
  --name
    required    string    body    Policy name. The value must start with a letter and can contain 2 to 64 characters, including letters, digits, and underscores (_).
  --policy_list.[N].column_name
    required    string    body    Name of a field in a table
  --policy_list.[N].column_type
    required    string    body    Data type of a field in a table
  --table_name
    required    string    body    Table name. For details about how to obtain it, see [Obtaining Tables in the Data Source](getDataTables.html).
  --policy_list.[N].algorithm_detail
    optional    string    body    Details of the algorithm used in the dynamic masking policy
  --policy_list.[N].algorithm_detail_dto.end
    optional    integer    body    End bit. The value must be greater than or equal to the value of **start**.
  --policy_list.[N].algorithm_detail_dto.int_target
    optional    integer    body    Value type
  --policy_list.[N].algorithm_detail_dto.start
    optional    integer    body    Start bit. The value must be greater than 0 and less than the value of **end**.
  --policy_list.[N].algorithm_detail_dto.string_target
    optional    string    body    String type. The value can be * or #.
  --policy_list.[N].algorithm_type
    optional    string    body    For details about the parameters of dynamic masking rules, see [Dynamic Masking Rules](dataartsstudio_01_1036.html).
    Dynamic masking algorithms for Hive data
    - **MASK**: masks letters and digits.
    - **MASK_SHOW_LAST_4**: shows only the last four characters.
    - **MASK_SHOW_FIRST_4**: shows only the first four characters.
    - **MASK_HASH**: replaces a value with its hash value.
    - **MASK_DATE_SHOW_YEAR**: masks the month and date.
    - **MASK_NULL NULL**: replaces a value with null.
    
    Dynamic masking algorithms for GaussDB(DWS) data
    - **DWS_ALL_MASK**: replaces all characters with asterisks (*).
    - **DWS_BACK_KEEP**: retains the last four characters and replaces the others with asterisks (*).
    - **DWS_FRONT_KEEP**: retains the first two characters and replaces the others with asterisks (*).
    - **DWS_SELF_CONFIG**: You need to enter the start position and end position and pass the character used for masking to the **detail** structure, for example, {"start": 1, "end": 2, "string_target": "*"}.
    
    [Dynamic masking algorithms for DLI data](tag:nohcs)
    - [**MASK**: masks letters and digits.](tag:nohcs)
    - [**MASK_SHOW_LAST_4**: shows only the last four characters.](tag:nohcs)
    - [**MASK_SHOW_FIRST_4**: shows only the first four characters.](tag:nohcs)
    - [**MASK_HASH**: replaces a value with its hash value.](tag:nohcs)
    - [**MASK_DATE_SHOW_YEAR**: masks the month and date.](tag:nohcs)
    - [**MASK_NULL**: replaces a value with null.](tag:nohcs)
  --schema_name
    optional    string    body    Name of a schema in the GaussDB(DWS) data
  --table_id
    optional    string    body    Table ID. For details about how to obtain it, see [Obtaining Tables in the Data Source](getDataTables.html).
  --user_groups
    optional    string    body    List of user groups. User group names are separated by commas (,). This parameter is optional, but either this parameter or **users** must be set. An example value is "userGroup1,userGroup2".
  --users
    optional    string    body    List of users. Usernames are separated by commas (,). This parameter is optional, but either this parameter or **user_groups** must be set. An example value is "user1,user2".
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio CreateSecurityDynamicMaskingPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio CreateSecurityDynamicMaskingPolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cluster_id": "string",
    "cluster_name": "string",
    "conn_id": "string",
    "conn_name": "string",
    "database_name": "string",
    "datasource_type": "HIVE",
    "name": "string",
    "policy_list": [
      {
        "algorithm_detail": "string",
        "algorithm_detail_dto": {
          "end": 0,
          "int_target": 0,
          "start": 0,
          "string_target": "string"
        },
        "algorithm_type": "string",
        "column_name": "string",
        "column_type": "string"
      }
    ],
    "schema_name": "string",
    "table_id": "string",
    "table_name": "string",
    "user_groups": "string",
    "users": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio CreateSecurityDynamicMaskingPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Policy ID
  name
    string    Policy name. The value must start with a letter and can contain 2 to 64 characters, including letters, digits, and underscores (_).
  datasource_type
    string    Data source type
    - Hive
    - GaussDB(DWS)
    - [DLI](tag:nohcs)
  cluster_id
    string    Cluster ID. You can obtain the cluster ID on the cluster management page. [When the data source type is DLI, set this parameter to **DLI**](tag:nohcs).
  cluster_name
    string    Cluster name. You can obtain the cluster name on the cluster management page. [When the data source type is DLI, set this parameter to **DLI**](tag:nohcs).
  database_name
    string    Database name. For details about how to obtain it, see [Obtaining Tables in the Data Source](getDataTables.html).
  table_id
    string    Table ID. For details about how to obtain it, see [Obtaining Tables in the Data Source](getDataTables.html).
  table_name
    string    Table name. For details about how to obtain it, see [Obtaining Tables in the Data Source](getDataTables.html).
  user_groups
    string    List of user groups. User group names are separated by commas (,). This parameter is optional, but either this parameter or **users** must be set. An example value is "userGroup1,userGroup2".
  users
    string    List of users. Usernames are separated by commas (,). This parameter is optional, but either this parameter or **user_groups** must be set. An example value is "user1,user2".
  conn_name
    string    Data connection name. For details about how to obtain it, see [Querying a Data Connection List](ListDataconnections.html).
  conn_id
    string    Data connection ID. For details about how to obtain it, see [Querying a Data Connection List](ListDataconnections.html).
  sync_status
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
  sync_msg
    string    Policy synchronization information
  sync_log
    string    Synchronization run log, which consists of the field synchronization information and a newline character
  create_time
    integer    Time when the policy was created
  create_user
    string    User who created the policy
  update_time
    integer    Time when the policy was updated
  update_user
    string    User who updated the policy
  schema_name
    string    Name of a schema in the GaussDB(DWS) data
  policy_list.[N].id
    string    ID of a field masking policy
  policy_list.[N].policy_set_id
    string    ID of a dynamic masking policy
  policy_list.[N].column_name
    string    Name of a field in a table
  policy_list.[N].column_type
    string    Data type of a field in a table
  policy_list.[N].algorithm_type
    string    For details about the parameters of dynamic masking rules, see [Dynamic Masking Rules](dataartsstudio_01_1036.html).
    Dynamic masking algorithms for Hive data
    - **MASK**: masks letters and digits.
    - **MASK_SHOW_LAST_4**: shows only the last four characters.
    - **MASK_SHOW_FIRST_4**: shows only the first four characters.
    - **MASK_HASH**: replaces a value with its hash value.
    - **MASK_DATE_SHOW_YEAR**: masks the month and date.
    - **MASK_NULL NULL**: replaces a value with null.
    
    Dynamic masking algorithms for GaussDB(DWS) data
    - **DWS_ALL_MASK**: replaces all characters with asterisks (*).
    - **DWS_BACK_KEEP**: retains the last four characters and replaces the others with asterisks (*).
    - **DWS_FRONT_KEEP**: retains the first two characters and replaces the others with asterisks (*).
    - **DWS_SELF_CONFIG**: You need to enter the start position and end position and pass the character used for masking to the **detail** structure, for example, {"start": 1, "end": 2, "string_target": "*"}.
    
    [Dynamic masking algorithms for DLI data](tag:nohcs)
    - [**MASK**: masks letters and digits.](tag:nohcs)
    - [**MASK_SHOW_LAST_4**: shows only the last four characters.](tag:nohcs)
    - [**MASK_SHOW_FIRST_4**: shows only the first four characters.](tag:nohcs)
    - [**MASK_HASH**: replaces a value with its hash value.](tag:nohcs)
    - [**MASK_DATE_SHOW_YEAR**: masks the month and date.](tag:nohcs)
    - [**MASK_NULL**: replaces a value with null.](tag:nohcs)
  policy_list.[N].sync_status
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
  policy_list.[N].algorithm_detail
    string    Details of the algorithm used in the dynamic masking policy
  policy_list.[N].algorithm_detail_dto.start
    integer    Start bit. The value must be greater than 0 and less than the value of **end**.
  policy_list.[N].algorithm_detail_dto.end
    integer    End bit. The value must be greater than or equal to the value of **start**.
  policy_list.[N].algorithm_detail_dto.int_target
    integer    Value type
  policy_list.[N].algorithm_detail_dto.string_target
    string    String type. The value can be * or #.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cluster_id": "dc425074-26b3-479c-9e2f-b103c0cdd90f",
  "cluster_name": "mrs_3x_autotest_do_not_del",
  "conn_id": "ae55cb5c44be4119b8958a3ba5d9a71f",
  "conn_name": "hive_xxxx_0520",
  "create_time": 1716195352790,
  "create_user": "ei_dayu_xxxx_01",
  "database_name": "bigdatatest",
  "datasource_type": "HIVE",
  "id": "e55577e76cb77f87cec2099b8074a88d",
  "name": "xxxx_unique_test",
  "policy_list": [
    {
      "algorithm_detail": null,
      "algorithm_detail_dto": null,
      "algorithm_type": "MASK_SHOW_LAST_4",
      "associated_id": null,
      "associated_policy_name": null,
      "column_name": "name",
      "column_type": "string",
      "id": "607218bdfdf8452cd0abe9354639c472",
      "policy_set_id": "e55577e76cb77f87cec2099b8074a88d",
      "sync_msg": null,
      "sync_status": "NOT_SYNC",
      "sync_time": null
    },
    {
      "algorithm_detail": null,
      "algorithm_detail_dto": null,
      "algorithm_type": "MASK_SHOW_FIRST_4",
      "associated_id": null,
      "associated_policy_name": null,
      "column_name": "a1",
      "column_type": "string",
      "id": "95cefff4b29e1db7fedb9b772739d7a0",
      "policy_set_id": "e55577e76cb77f87cec2099b8074a88d",
      "sync_msg": null,
      "sync_status": "NOT_SYNC",
      "sync_time": null
    }
  ],
  "schema_id": null,
  "schema_name": null,
  "sync_log": null,
  "sync_msg": null,
  "sync_status": "NOT_SYNC",
  "table_id": "NativeTable-ae55cb5c44be4119b8958a3ba5d9a71f-bigdatatest-dws_gglllsss",
  "table_name": "dws_gglllsss",
  "update_time": 1716195352790,
  "update_user": "ei_dayu_xxxx_01",
  "user_groups": "DataArts User",
  "users": "user1,user2,user3,user4"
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
