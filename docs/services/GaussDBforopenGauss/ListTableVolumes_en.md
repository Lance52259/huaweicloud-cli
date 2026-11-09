# ListTableVolumes

This API is used to query the storage usage of tables in a specified schema.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `POST /v3.1/{{project_id}}/instances/{{instance_id}}/table-volume`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn
    - en-us
    **Default Value**:
    en-us
  --instance_id
    required    string    path    **Definition**:
    Instance ID, this parameter is the unique identifier for the instance created by the user.
    **Constraints**:
    N/A
    **Range**:
    Can only consist of English letters and numbers, with a length of 36 characters.
    **Default Value**:
    N/A
  --database_name
    required    string    body    **Definition**:
    Database name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --schema_names.[N]
    required    array<string>    body    **Definition**:
    Schema name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --limit
    optional    integer    body    **Definition**:
    Number of records returned by a query.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --offset
    optional    integer    body    **Definition**:
    Index offset.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --sort_key
    optional    string    body    **Definition**:
    Sorting field.
    **Constraints**:
    N/A
    **Range**:
    table_size: table size  id: table ID  table_name: table name  table_owner: name of the user that the table belongs to  database_name: database name  schema_name: schema name  is_part_type: whether the table or index has the property of a partitioned table  is_hash_cluster_key: whether the table contains a hash-partitioned column  tuples: number of rows in the table  create_time: creation time  update_time: modification time  average_size: average table size (total table size divided by the number of DNs), which is the ideal size of tables distributed on each DN  max_ratio: ratio of the maximum table size on a single DN to the total table size  min_ratio: ratio of the minimum table size on a single DN to the total table size  skew_size: table skew (the maximum table size on a single DN minus the minimum table size on a single DN)  skew_ratio: table skew ratio (skew size divided by total table size)  skew_stddev: standard deviation of table distribution (For two tables of the same size, a larger deviation indicates a more severe skew.)
    **Default Value**:
    N/A
  --sort_order
    optional    string    body    **Definition**:
    Sorting method.
    **Constraints**:
    N/A
    **Range**:
    DESC: descending order  ASC: ascending order
    **Default Value**:
    N/A
  --table_name
    optional    string    body    **Definition**:
    Table name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --user_name
    optional    string    body    **Definition**:
    Username.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ListTableVolumes --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ListTableVolumes --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "database_name": "db_tpcc",
    "limit": 0,
    "offset": 0,
    "schema_names": [
      {}
    ],
    "sort_key": "table_name",
    "sort_order": "asc",
    "table_name": "Table_AAA",
    "user_name": "admin"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforopenGauss ListTableVolumes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  table_volumes.[N].table_size
    string    **Definition**:
    Table size.
    **Range**:
    N/A
  table_volumes.[N].id
    string    **Definition**:
    Table ID.
    **Range**:
    N/A
  table_volumes.[N].table_name
    string    **Definition**:
    Table name.
    **Range**:
    N/A
  table_volumes.[N].table_owner
    string    **Definition**:
    Username of a table.
    **Range**:
    N/A
  table_volumes.[N].schema_name
    string    **Definition**:
    Schema name.
    **Range**:
    N/A
  table_volumes.[N].database_name
    string    **Definition**:
    Database name.
    **Range**:
    N/A
  table_volumes.[N].is_part_type
    boolean    **Definition**:
    Whether the table or index has the property of a partitioned table.
    **Range**:
    - true: The table or index has the property of a partitioned table.
    - false: The table or index does not have the property of a partitioned table.
  table_volumes.[N].is_hash_cluster_key
    boolean    **Definition**:
    Whether the table contains a hash-partitioned column.
    **Range**:
    - true: The table contains a hash-partitioned column.
    - false: The table does not contain a hash-partitioned column.
  table_volumes.[N].tuples
    string    **Definition**:
    Number of rows in the table.
    **Range**:
    N/A
  table_volumes.[N].create_time
    string    **Definition**:
    Creation time.
    **Range**:
    N/A
  table_volumes.[N].update_time
    string    **Definition**:
    Update time.
    **Range**:
    N/A
  table_volumes.[N].average_size
    string    **Definition**:
    Average table size (total table size divided by the number of DNs), which is the ideal size of tables distributed on each DN.
    **Range**:
    N/A
  table_volumes.[N].max_ratio
    string    **Definition**:
    Ratio of the maximum table size on a single DN to the total table size.
    **Range**:
    N/A
  table_volumes.[N].min_ratio
    string    **Definition**:
    Ratio of the minimum table size on a single DN to the total table size.
    **Range**:
    N/A
  table_volumes.[N].skew_size
    string    **Definition**:
    Table skew (the maximum table size on a single DN minus the minimum table size on a single DN).
    **Range**:
    N/A
  table_volumes.[N].skew_ratio
    string    **Definition**:
    Table skew ratio (skew size divided by total table size).
    **Range**:
    N/A
  table_volumes.[N].skew_stddev
    string    **Definition**:
    Standard deviation of table distribution. (For two tables of the same size, a larger deviation indicates a more severe skew.)
    **Range**:
    N/A
  total_count
    integer    **Definition**:
    Total storage usage of tables in a database.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
