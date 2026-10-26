# ListColdTableMetas

This API is used to query cold table metadata.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3.1/{{project_id}}/instances/{{instance_id}}/cold-tables/meta`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**
    
    Request language type.
    
    **Constraints**
    
    N/A
    
    **Range**
    - **en-us**: English
    - **zh-cn**: Chinese
    
    **Default Value**
    
    en-us
  --instance_id
    required    string    path    **Definition**
    
    Instance ID, which uniquely identifies an instance.
    
    To obtain this value, see [Querying DB Instances](https://support.huaweicloud.com/intl/en-us/api-taurusdb/ListGaussMySqlInstancesUnifyStatus.html).
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value contains 36 characters with a suffix of **in07**. Only letters and digits are allowed.
    
    **Default Value**
    
    N/A
  --limit
    optional    integer    query    **Definition**
    
    Number of records returned by a query.
    
    **Constraints**
    
    The value must be a non-negative integer.
    
    **Range**
    
    1–100
    
    **Default Value**
    
    10
  --offset
    optional    integer    query    **Definition**
    
    Index offset. The query starts from the next piece of data indexed by this parameter.
    
    **Constraints**
    
    The value must be a non-negative integer.
    
    **Range**
    
    ≥0
    
    **Default Value**
    
    0
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB ListColdTableMetas --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB ListColdTableMetas --skeleton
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
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDB ListColdTableMetas --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    **Definition**
    
    Total number of cold table metadata records.
    
    **Range**
    
    ≥ 0
  meta_info.[N].space_id
    string    **Definition**
    
    Tablespace ID.
    
    **Range**
    
    N/A
  meta_info.[N].dd_id
    string    **Definition**
    
    Table ID.
    
    **Range**
    
    N/A
  meta_info.[N].database_name
    string    **Definition**
    
    Database name of a cold table.
    
    **Range**
    
    N/A
  meta_info.[N].table_name
    string    **Definition**
    
    Name of a cold table.
    
    **Range**
    
    N/A
  meta_info.[N].partition_name
    string    **Definition**
    
    Name of a cold table partition.
    
    **Range**
    
    N/A
  meta_info.[N].expiration_time
    integer    **Definition**
    
    Validity period of a cold table, in seconds.
    
    **Range**
    
    ≥ 0
  meta_info.[N].retained_time
    integer    **Definition**
    
    Time that a cold table has been retained, in seconds.
    
    **Range**
    
    ≥ 0
  meta_info.[N].data_size
    number    **Definition**
    
    Data volume of a cold table, in MB.
    
    **Range**
    
    ≥ 0
  total_data_size
    number    **Definition**
    
    Total data volume of a cold table, in MB.
    
    **Range**
    
    ≥ 0
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "meta_info": [
    {
      "data_size": 1,
      "database_name": "test_db",
      "dd_id": "100",
      "expiration_time": 691200,
      "partition_name": "p1",
      "retained_time": 0,
      "space_id": "20",
      "table_name": "test_table"
    }
  ],
  "total": 1,
  "total_data_size": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
