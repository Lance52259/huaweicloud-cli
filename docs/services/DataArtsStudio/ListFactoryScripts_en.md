# ListFactoryScripts

This API is used to query the script list.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v2/{{project_id}}/factory/scripts`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    Workspace ID. For details about how to obtain the workspace ID, see [Instance ID and Workspace ID](dataartsstudio_02_0350.xml).
  --X-Project-Id
    optional    string    header    Project ID. For details about how to obtain the project ID, see [Project ID and Account ID](projectid_accountid.xml).
    
    This parameter is mandatory for API requests that use AK/SK authentication in multi-project scenarios.
  --limit
    optional    integer    query    Page return results, specifying the maximum number of records per page, ranging from 1 to 100.
    Default value: 10.
  --offset
    optional    integer    query    The starting page of pagination, with a default value of 0. The value range is greater than or equal to 0.
  --script_name
    optional    string    query    script name
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ListFactoryScripts --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ListFactoryScripts --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "script_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ListFactoryScripts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of scripts
  scripts.[N].name
    string    The script name can only contain five characters, English letters, numbers, Chinese characters, dashes, and dots, and its length is less than or equal to 128 characters. Script names cannot be duplicated.
  scripts.[N].type
    string    script type
    - FlinkSQL: Flink SQL
    - DLISQL：DLI SQL
    - SparkSQL: MRS Spark SQL
    - HiveSQL: MRS Hive SQL
    - DWSSQL: DWS SQL
    - RDSSQL: RDS SQL
    - Shell: Shell Script
    - PYTHON：Python Script
    - PRESTO: MRS Presto SQL
    - ClickHouseSQL: MRS ClickHouse SQL
    - HetuEngineSQL: MRS HetuEngine SQL
    - ImpalaSQL: MRS Impala SQL
    - SparkPython: MRS Spark Python Script
  scripts.[N].directory
    string    The directory path where the script is located
    Through the DataArts Studio management console>Data Development, select "Data Development>Script Development" from the left-hand list. On the directory tree of the script, you can view the currently created directory, which defaults to the root directory.
  scripts.[N].id
    string    script id。
  scripts.[N].create_user
    string    Script creator
  scripts.[N].connection_name
    string    The connection name associated with the script. When the type parameter value is one of DLISQL, SparkSQL, HiveSQL, DWSSQL, Shell, PRESSTO, ClickHouseSQL, ImpalaSQL, HetuEngineSQL, RDSSQL, this parameter is mandatory. Users can retrieve existing connections in the current system by querying the connection list (pending offline) interface. The default value is empty.
  scripts.[N].database
    string    The database associated with executing SQL statements only supports this parameter when the type parameter value is one of DLISQL, SparkSQL, HiveSQL, DWSSQL, PRESSTO, ClickHouseSQL, ImpalaSQL, HetuEngineSQL, or RDSSQL.
    - When the type is DLISQL, database information can be obtained by viewing all database interfaces.
    - When the type is other, it is necessary to connect to the cluster through JDBC and query database information. The default value is empty.
  scripts.[N].queue_name
    string    The DLI resource queue name is only supported when the type parameter value is DLISQL. You can obtain queue information by querying the queue list interface. The default value is empty.
  scripts.[N].configuration
    object    User defined configuration parameters applicable to this job exist when the type parameter value is DLISQL. Please refer to DLI's conf parameter description for the list of currently supported configuration items. The default value is empty.
  scripts.[N].description
    string    Script description, The length cannot exceed 255 characters.
  scripts.[N].owner
    string    Responsible person's name.
  scripts.[N].modify_time
    integer    Script last modify time.
  scripts.[N].version
    integer    Script latest submitted version.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "scripts": [
    {
      "connection_name": "hive_test",
      "create_user": "test_user",
      "database": "default",
      "description": "",
      "directory": "/",
      "id": "ff8080819627db89019627ee57cb0007;",
      "modify_time": 1762156402586,
      "name": "hive_test_sql",
      "owner": "ei_dlf_l00341563",
      "type": "HiveSQL",
      "version": 4
    },
    {
      "connection_name": "hots_test_xie",
      "create_user": "test_user",
      "description": "",
      "directory": "/",
      "id": "ff8080819627db89019647ee57cb0007;",
      "modify_time": 1762853642305,
      "name": "test_shell",
      "owner": "ei_dlf_l00341563",
      "type": "Shell",
      "version": 7
    }
  ],
  "total": 2
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLF.3051",
  "error_msg": "The request parameter is invalid."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
