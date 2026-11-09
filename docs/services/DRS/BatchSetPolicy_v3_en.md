# BatchSetPolicy

- This API is used to configure synchronization policies in batches, including conflict policies, DROP DATASE filtering, and object synchronization scope.
- This API is used to set the Kafka synchronization policy.

- Service: DRS (DRS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/jobs/batch-sync-policy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --jobs.[N].job_id
    required    string    body    Task ID.
  --jobs.[N].conflict_policy
    optional    string    body    Conflict policy.
    **ignore**: The conflict is ignored.
    **overwrite**: Conflicting data is overwritten.
    **stop**: The conflict fails.
  --jobs.[N].ddl_topic
    optional    string    body    Topic for storing DDLs. This parameter is mandatory when Kafka serves as the destination database and **ddl_trans** is **true**. The value is the name of an existing topic in the destination database. Ensure that there are topics in the destination database.
  --jobs.[N].ddl_trans
    optional    boolean    body    Whether to synchronize DDL during incremental synchronization.
  --jobs.[N].export_snapshot
    optional    boolean    body    Whether to export data in snapshot mode during PostgreSQL full synchronization. If this parameter is not specified, the default value is false.
  --jobs.[N].file_and_position
    optional    string    body    - When MySQL serves as the source database, run **show master status** to obtain the start point of the source database and set **File** and **Position** as prompted. For example, mysql-bin.000277:805, in which the file name can contain only 1 to 60 characters and cannot contain the following special character <>&:"\'/\\\\, the file number can contain only 3 to 20 digits, the binlog event position can contain only 1 to 20 digits, and the total length cannot exceed 100 characters. The value is in the format of File_name.file_number:Event_position.
    - When MongoDB serves as the source database, the source database logs are obtained from within the time range of the oplog, starting with the current start position. To check whether the start position is within the oplog time range, run **db.getReplicationInfo()** for a non-cluster instance, and for a cluster instance, run **db.watch([], {startAtOperationTime: Timestamp(xx, xx)})**, where xx is the start position you specified. The value is in the format of timestamp:incre. The values of **timestamp** and **incre** are integers ranging from 1 to 2,147,483,647.
  --jobs.[N].filter_ddl_policy
    optional    string    body    DDL filtering policy.
  --jobs.[N].gtid_set
    optional    string    body    - This parameter is mandatory for tasks whose source database is MySQL. Run **show master status** to obtain the start point of the source database and set **Executed_Gtid_Set** as prompted. (If the source database is MySQL 5.5, synchronization tasks are not supported.)
    - Chinese characters and the following special characters are not allowed: <>&"\'/\\\\ Enter a maximum of 2048 characters.
  --jobs.[N].index_trans
    optional    boolean    body    Whether to synchronize indexes during incremental synchronization.
  --jobs.[N].is_fill_materialized_view
    optional    boolean    body    Whether to fill the materialized view during PostgreSQL full synchronization. If this parameter is not set, the default value is false.
  --jobs.[N].kafka_data_format
    optional    string    body    Format of data delivered to Kafka. If this parameter is left empty, the default format is json.
  --jobs.[N].partition_policy
    optional    string    body    Policy for synchronizing data to the Kafka partition. Available options:- **0**: Partitions are differentiated by the hash values of **database_name.schema_name.table_name**.- **1**: Topics are synchronized to partition 0.- **2**: Partitions are identified by the hash values of the primary key.- **3**: Partitions are differentiated by the hash values of **database_name.schema_name**.If **topic_policy** is set to **0**, the value can be **0**, **1**, **2**, or **3**. If **topic_policy** is set to **1**, the value can be **1** or **2**. If **topic_policy** is set to **2**, the value can be **0**, **1**, or **3**. If **topic_policy** is set to **3**, the value can be **0** or **1**.
  --jobs.[N].partitions_num
    optional    string    body    Number of partitions. The value ranges from 1 to 2147483647. This parameter is mandatory when topic_policy is set to 1, 2, or 3. If this parameter is not specified, the default value is 1.
  --jobs.[N].replication_factor
    optional    string    body    Number of replicas. The value ranges from 1 to 32767. This parameter is mandatory when topic_policy is set to 1, 2, or 3. If this parameter is not specified, the default value is 1.
  --jobs.[N].slot_name
    optional    string    body    Replication slot name. This parameter is mandatory for primary/standby gaussdbv5ha-to-kafka tasks.
  --jobs.[N].topic
    optional    string    body    Topic name. This parameter is mandatory when topic_policy is set to 0. Ensure that the topic exists.
  --jobs.[N].topic_name_format
    optional    string    body    The topic name format. This parameter is required if **topic_policy** is set to **1**, **2**, or **3**.- If **topic_policy** is set to **1**, the topic name supports the database and schema names as variables. Other characters are considered as constants. **$database$** indicates the database name, and **$schema$** indicates the schema name. If this parameter is left blank, the default value is **$database$-$schema$**.- If **topic_policy** is set to **2**, the topic name supports the database name as a variable. Other characters are considered as constants. If this parameter is left blank, the default value is **$database$**.If **topic_policy** is set to **3**, the topic name supports the names of database, schema, and table as variables. Other characters are considered as constants. **$database$** indicates the database name, **$schema$** indicates the schema name, and **$tablename$** indicates the table name. If this parameter is left blank, the default value is **$database$-$schema$-$tablename$**.
  --jobs.[N].topic_policy
    optional    string    body    Topic synchronization policy. This parameter is mandatory when destination database is Kafka. Available options:
    **0**: A specified topic.
    **1**: Automatically generated in **database_name-schema_name-table_name** format.
    **2**: Automatically generated based on the database name.
    **3**: Automatically generated in **database_name-schema_name** format.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS BatchSetPolicy/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS BatchSetPolicy/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "jobs": [
      {
        "conflict_policy": "ignore",
        "ddl_topic": "string",
        "ddl_trans": true,
        "export_snapshot": true,
        "file_and_position": "string",
        "filter_ddl_policy": "drop_database",
        "gtid_set": "string",
        "index_trans": true,
        "is_fill_materialized_view": true,
        "job_id": "string",
        "kafka_data_format": "json",
        "partition_policy": "0",
        "partitions_num": "string",
        "replication_factor": "string",
        "slot_name": "string",
        "topic": "string",
        "topic_name_format": "string",
        "topic_policy": "0"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DRS BatchSetPolicy/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  results.[N].id
    string    Task ID.
  results.[N].status
    string    Task status.
    **success**: The task is successful.
    **failed**: The task failed.
  results.[N].error_code
    string    Error code.
  results.[N].error_msg
    string    Error message.
  count
    integer    Total number.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "results": [
    {
      "id": "19557d51-1ee6-4507-97a6-8f69164jb201",
      "status": "success"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
