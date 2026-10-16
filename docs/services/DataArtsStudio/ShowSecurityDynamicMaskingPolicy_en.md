# ShowSecurityDynamicMaskingPolicy

This API is used to query the details of a data masking policy.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v1/{{project_id}}/security/masking/dynamic/policies/{{id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    workspace message
  --id
    required    string    path    ID of a dynamic masking policy
```

## Examples

```bash
hcloud DataArtsStudio ShowSecurityDynamicMaskingPolicy --cli-profile=profileName --project_id=value --workspace=value --id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
  "cluster_name": "mrs_3x_xxxx_do_not_del",
  "conn_id": "ae55cb5c44be4119b8958a3ba5d9a71f",
  "conn_name": "hive_xxxx_0520",
  "create_time": 1716195990000,
  "create_user": "ei_dayu_xxxx_01",
  "database_name": "bigdatatest",
  "datasource_type": "HIVE",
  "id": "7ea6b287dfd34b81c5eb627de2fd3401",
  "name": "xxxx",
  "policy_list": [
    {
      "algorithm_detail": null,
      "algorithm_detail_dto": null,
      "algorithm_type": "MASK_HASH",
      "associated_id": null,
      "associated_policy_name": null,
      "column_name": "rr",
      "column_type": "string",
      "id": "3ced68b49ce558507af65207d880e51f",
      "policy_set_id": "7ea6b287dfd34b81c5eb627de2fd3401",
      "sync_msg": null,
      "sync_status": "NOT_SYNC",
      "sync_time": null
    }
  ],
  "schema_id": null,
  "schema_name": null,
  "sync_log": "",
  "sync_msg": null,
  "sync_status": "NOT_SYNC",
  "table_id": "NativeTable-ae55cb5c44be4119b8958a3ba5d9a71f-bigdatatest-chuan",
  "table_name": "xxxx",
  "update_time": 1716195990000,
  "update_user": "ei_dayu_xxxx_01",
  "user_groups": "xxxx",
  "users": ""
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
