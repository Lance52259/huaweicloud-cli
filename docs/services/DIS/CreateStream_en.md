# CreateStream

This API is used to create a stream.

- When creating a stream, specify a stream type (common or advanced) and the number of partitions.
- A maximum of 10 advanced stream partitions and 50 common stream partitions can be created for an account by default. You can submit a work order to increase the quota.

- Service: DIS (DIS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/streams`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --partition_count
    required    integer    body    Number of partitions.
    
    Partitions are the base throughput unit of the DIS stream.
  --stream_name
    required    string    body    Stream name.
    
    The stream name can contain 1 to 64 characters, including letters, digits, underscores (_), and hyphens (-).
  --auto_scale_enabled
    optional    boolean    body    Whether to enable auto scaling.
    
    - **true**: Auto scaling is enabled.
    - **false**: Auto scaling is disabled.
    
    By default, auto scaling is disabled.
  --auto_scale_max_partition_count
    optional    integer    body    Maximum number of partitions for automatic scale-up when auto scaling is enabled.
  --auto_scale_min_partition_count
    optional    integer    body    Minimum number of partitions for automatic scale-down when auto scaling is enabled.
  --compression_format
    optional    string    body    Data compression type. Currently, the following compression types are supported:
    
    - snappy
    - gzip
    - zip
    
    By default, data is not compressed.
  --csv_properties.delimiter
    optional    string    body    Data separator
  --data_duration
    optional    integer    body    Data retention period.
    
    Value range: 24–72
    
    Unit: hour
    
    If this parameter is left unspecified, the default value will be used.
  --data_schema
    optional    string    body    Source data structure that defines JSON and CSV formats. It is described in the syntax of the Avro schema.
  --data_type
    optional    string    body    Source data type.
    
    - **BLOB**: a collection of binary data stored as a single entity in a database management system
    - **JSON**: an open-standard file format that uses human-readable text to transmit data objects consisting of attribute-value pairs and array data types
    - **CSV**: a simple text format for storing tabular data in a plain text file. Commas are used as delimiters.
    
    Default value: **BLOB**
  --stream_type
    optional    string    body    Stream type.
    
    - **COMMON**: a common stream with a bandwidth of 1 Mbit/s
    - **ADVANCED**: an advanced stream with a bandwidth of 5 Mbit/s
  --sys_tags.[N].key
    optional    string    body    Tag key.
    
    - It cannot be left blank.
    
    - Its value must be **_sys_enterprise_project_id**.
  --sys_tags.[N].status
    optional    string    body    -
  --sys_tags.[N].value
    optional    string    body    Value.
    
    The value is the enterprise project ID, which needs to be obtained on the enterprise management page.
    
    - It is a 36-digit UUID.
  --tags.[N].key
    optional    string    body    Tag key.
    
    - It cannot be left blank.
    
    - It must be unique for each resource.
    
    - It can contain uppercase and lowercase letters, digits, hyphens (-), underscores (_), and Unicode characters (\u4E00-\u9FFF).
  --tags.[N].value
    optional    string    body    Value.
    
    - It can contain a maximum of 43 characters.
    
    - It can contain uppercase and lowercase letters, digits, periods (.), hyphens (-), underscores (_), and Unicode characters (\u4E00-\u9FFF).
    
    - It can only contain digits, letters, hyphens (-), and underscores (_).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DIS CreateStream --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DIS CreateStream --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "auto_scale_enabled": true,
    "auto_scale_max_partition_count": 0,
    "auto_scale_min_partition_count": 0,
    "compression_format": "snappy",
    "csv_properties": {
      "delimiter": ","
    },
    "data_duration": 24,
    "data_schema": "string",
    "data_type": "JSON",
    "partition_count": 1,
    "stream_name": "new-stream",
    "stream_type": "COMMON",
    "sys_tags": [
      {
        "key": "_sys_enterprise_project_id",
        "status": "_sys_enterprise_project_id",
        "value": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
      }
    ],
    "tags": [
      {
        "key": "key1",
        "value": "value1"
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
hcloud DIS CreateStream --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
