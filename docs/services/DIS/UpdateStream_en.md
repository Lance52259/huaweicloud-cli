# UpdateStream

This API is used to update the information about a specified stream.

- Service: DIS (DIS)
- API Version: v2
- Request: `PUT /v3/{{project_id}}/streams/{{stream_name}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --stream_name
    required    string    path    Name of the stream whose partition quantity needs to be changed
  --stream_name
    required    string    body    Name of the stream to be updated
  --auto_scale_enabled
    optional    boolean    body    Whether to enable auto scaling.
    
    - **true**: Auto scaling is enabled.
    - **false**: Auto scaling is disabled.
    
    By default, auto scaling is disabled.
  --auto_scale_max_partition_count
    optional    integer    body    Maximum number of partitions for automatic scale-up when auto scaling is enabled
  --auto_scale_min_partition_count
    optional    integer    body    Minimum number of partitions for automatic scale-down when auto scaling is enabled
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
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DIS UpdateStream --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DIS UpdateStream --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "auto_scale_enabled": "true",
    "auto_scale_max_partition_count": 0,
    "auto_scale_min_partition_count": 0,
    "data_duration": 24,
    "data_schema": "JSON",
    "data_type": "JSON",
    "stream_name": "new-stream"
  },
  "path": {
    "project_id": "value",
    "stream_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DIS UpdateStream --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
