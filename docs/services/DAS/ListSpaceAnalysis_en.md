# ListSpaceAnalysis

This API is used to obtain the space analysis data list. The file system generated instance-level data, and the **information_schema.tables** table generates database-level and table-level data. **Space & Metadata Analysis** allows you to analyze a maximum of 10,000 tables. If tablespace data is missing, there may be too many instance tables, or the account password has not been saved. If the account password has not been saved, use the user management interface or page to save the database account. MySQL, GaussDB(for MySQL) and SQLServer are supported.

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/space-analysis`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --instance_id
    required    string    path    Instance ID
  --datastore_type
    required    string    query    Engine type
  --object_type
    required    string    query    Object type
  --database_id
    optional    string    query    Database ID
  --limit
    optional    string    query    Number of records to be queried. Value range **1** to **100**. The default value is **100**. The value must be a positive integer.
  --offset
    optional    string    query    Offset If **offset** is set to *N*, the resource query starts from the *N*+1 piece of data. **0**, indicating that the query starts from the first piece of data. The value cannot be a negative number. The value must be an integral multiple of **limit**.
  --show_instance_info
    optional    string    query    Whether to return instance data. The value can be **true** or **false**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ListSpaceAnalysis --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ListSpaceAnalysis --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "database_id": "value",
    "datastore_type": "value",
    "limit": "value",
    "object_type": "value",
    "offset": "value",
    "show_instance_info": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS ListSpaceAnalysis --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total records
  db_objects.[N].object_type
    string    Object type. If the object type is **table**, **database_id** must be transferred.
  db_objects.[N].object_name
    string    Object name
  db_objects.[N].object_id
    string    Object ID
  db_objects.[N].used_size
    integer    Used space, in bytes
  db_objects.[N].data_size
    integer    Data space, in bytes
  db_objects.[N].index_size
    integer    Index space, in bytes
  db_objects.[N].free_size
    integer    Fragment space, in bytes
  db_objects.[N].free_rate
    number    Fragmentation Rate
  db_objects.[N].estimated_rows
    integer    Rows of estimated values, in bytes
  db_objects.[N].db_name
    string    database name
  instance_info.total_size
    integer    Total space of an instance, in bytes. GaussDB(for MySQL) does not return this value.
  instance_info.used_size
    integer    Used space, in bytes
  instance_info.data_size
    integer    Data space, in bytes
  instance_info.log_size
    integer    Log space, in bytes
  instance_info.avg_daily_growth
    integer    Average daily data growth in the last seven days, in bytes
  instance_info.last_result_time
    integer    Time of the last result analysis. It is a timestamp in milliseconds.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "db_objects": [
    {
      "data_size": 129646592,
      "db_name": "db_01",
      "estimated_rows": 200221,
      "free_rate": 0.2493,
      "free_size": 8388608,
      "index_size": 38895616,
      "object_name": "db_01",
      "object_type": "database",
      "used_size": 171687936
    },
    {
      "data_size": 41484288,
      "db_name": "test_db",
      "estimated_rows": 1101501,
      "free_rate": 0.0325,
      "free_size": 6291456,
      "index_size": 38895616,
      "object_name": "test_db",
      "object_type": "database",
      "used_size": 84574208
    }
  ],
  "instance_info": {
    "data_size": 256262144,
    "last_result_time": 1615323657065,
    "log_size": 2100001252,
    "total_size": 42949672960,
    "used_size": 2635862016
  },
  "total": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
