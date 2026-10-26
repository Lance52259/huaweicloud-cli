# ShowStarrocksParams

This API is used to query parameters by node type.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/starrocks/configurations`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type. Default value: **en-us**.
    Value:
    - **en-us**
    - **zh-cn**
  --instance_id
    required    string    path    Instance ID, which is compliant with the UUID format.
  --node_type
    required    string    query    Node type. Value:
    - **be**
    - **fe**
  --limit
    optional    integer    query    Number of records to be queried. The default value is **100**. The value must be a positive integer ranging from 1 to 100.
  --offset
    optional    integer    query    Index offset. If **offset** is set to *N*, the resource query starts from the *N*+1 piece of data. The value is **0** by default, indicating that the query starts from the first piece of data. The value cannot be a negative number. Index offset. If **offset** is set to *N*, the resource query starts from the *N*+1 piece of data. The value is **0** by default, indicating that the query starts from the first piece of data. The value cannot be a negative number.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB ShowStarrocksParams --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB ShowStarrocksParams --skeleton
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
    "node_type": "value",
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDB ShowStarrocksParams --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  configurations.datastore_version_name
    string    Database version name.
  configurations.datastore_name
    string    Database name.
  configurations.configuration_id
    string    **Definition**
    
    Parameter template ID.
    
    **Range**
    
    The value contains 36 characters, starting with a UUID and ending with **pr07**. Only letters and digits are allowed.
  configurations.created
    string    Creation time. The format is yyyy-mm-ddThh:mm:ssZ.
    
    **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, if the time zone offset is one hour, "+0100" is displayed.
  configurations.updated
    string    Update time. The format is yyyy-mm-ddThh:mm:ssZ.
    
    **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, if the time zone offset is one hour, "+0100" is displayed.
  total_count
    integer    Total number of parameters.
  parameter_values.[N].name
    string    Parameter name.
  parameter_values.[N].value
    string    Parameter value.
  parameter_values.[N].restart_required
    boolean    Whether a reboot is required.
    - **false**: no
    - **true**: yes
  parameter_values.[N].readonly
    boolean    Whether the parameter is read-only.
    - **false**: no
    - **true**: yes
  parameter_values.[N].value_range
    string    Parameter value range. If the type is **Integer**, the value is **0** or **1**. If the type is **Boolean**, the value is **true** or **false**.
  parameter_values.[N].type
    string    Parameter type. The options are as follows:
    - string
    - integer
    - boolean 
    - list 
    - float
  parameter_values.[N].description
    string    Parameter description.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"{\n    \"configurations\": {\n        \"datastore_name\": \"taurus\",\n        \"datastore_version_name\": \"2.0\",\n        \"created\": \"2024-05-17T02:58:32+0000\",\n        \"updated\": \"2024-05-17T08:51:45+0000\"\n    },\n    \"parameter_values\": [\n        {\n            \"name\": \"auto_increment_increment\",\n            \"value\": \"1\",\n            \"restart_required\": false,\n            \"readonly\": false,\n            \"value_range\": \"1-65535\",\n            \"type\": \"integer\",\n            \"description\": \"**auto_increment_increment** and **auto_increment_offset** are used for master-to-master replication and to control the operations of the AUTO_INCREMENT column.\" \"\n        },\n    ],\n    \"total_count\": 140\n}"
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.280292",
  "error_msg": "Invalid database username."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DBS.280292",
  "error_msg": "Invalid database username."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
