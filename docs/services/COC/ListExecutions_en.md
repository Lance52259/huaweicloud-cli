# ListExecutions

Querying the Work Order List.

- Service: COC (COC)
- API Version: v1
- Request: `GET /v1/executions`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --creator
    optional    string    query    Creator, fuzzy search
  --document_id
    optional    string    query    Job ID
  --document_name
    optional    string    query    Job name, fuzzy search
  --end_time
    optional    integer    query    End time, earlier than
  --exclude_child_executions
    optional    boolean    query    No sub-ticket is returned for list query
  --limit
    optional    integer    query    Pagination parameter: maximum number of records returned on each page. If this parameter is not transferred, 10 records are queried on the first page
  --offset
    optional    integer    query    Pagination parameter: The query starts from the next record specified by offset. If this parameter is not transferred, the default value is 0.
  --start_time
    optional    integer    query    Start time, later than
  --tags
    optional    string    query    Label filtering condition, for example, ?tags=key1=value1,key2=value2.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud COC ListExecutions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC ListExecutions --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "creator": "value",
    "document_id": "value",
    "document_name": "value",
    "end_time": 1,
    "exclude_child_executions": true,
    "limit": 1,
    "offset": 1,
    "start_time": 1,
    "tags": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud COC ListExecutions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  error_code
    string    Error Code
  error_msg
    string    Error information
  data.[N].id
    string    id
  data.[N].execution_id
    string    Unique ID of a work order
  data.[N].document_name
    string    Job Name
  data.[N].document_id
    string    Job ID
  data.[N].document_version_id
    string    Job version ID
  data.[N].document_version
    string    Job Version Number
  data.[N].start_time
    integer    Work order execution start time
  data.[N].end_time
    integer    Work order execution end time
  data.[N].update_time
    integer    Work Order Update Time
  data.[N].creator
    string    Time when a ticket is created
  data.[N].status
    string    Work Order Status
  data.[N].description
    string    Work Order Execution Description
  data.[N].parameters.[N].key
    string    Parameter Name
  data.[N].parameters.[N].value
    string    Parameter Value
  data.[N].sys_tags.[N].key
    string    Key of a tag
  data.[N].sys_tags.[N].value
    string    Tag value
  data.[N].tags.[N].key
    string    Key of a tag
  data.[N].tags.[N].value
    string    Tag value
  data.[N].type
    string    Work order type. The options are Batch, Rate_Control, and NORMAL
  data.[N].target_parameter_name
    string    Specified parameters for rate mode execution
  data.[N].targets.[N].key
    string    Execution type of the rate mode. The value is InstanceValues
  data.[N].targets.[N].values.[N]
    array<object>    Execution element in rate mode. Currently, only cmdb resources are supported
  total
    integer    Total
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    "string"
  ],
  "error_code": "string",
  "error_msg": "string",
  "total": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
