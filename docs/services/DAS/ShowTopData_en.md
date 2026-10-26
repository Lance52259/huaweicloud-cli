# ShowTopData

get Top data

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/space/get-top-data`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --end_time
    required    integer    query    end time (Unix timestamp), unit: milliseconds
  --engine_type
    required    string    query    database engine type
  --object_type
    required    string    query    database/table object type
  --keyword
    optional    string    query    keyword
  --node_id
    optional    string    query    Node ID
  --order
    optional    string    query    sorting method
  --order_by
    optional    string    query    Sort field
  --page_num
    optional    integer    query    page number
  --page_size
    optional    integer    query    page size
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ShowTopData --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ShowTopData --skeleton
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
    "end_time": 1,
    "engine_type": "value",
    "keyword": "value",
    "node_id": "value",
    "object_type": "value",
    "order": "value",
    "order_by": "value",
    "page_num": 1,
    "page_size": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS ShowTopData --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  top_data_list.[N].db_name
    string    database name
  top_data_list.[N].table_name
    string    Table name
  top_data_list.[N].file
    number    physical file size, unit MB
  top_data_list.[N].data
    number    data space, unit MB
  top_data_list.[N].free
    number    fragmentation space, unit MB
  top_data_list.[N].free_rate
    number    fragmentation rate
  top_data_list.[N].index
    number    index space, unit MB
  top_data_list.[N].rows_count
    number    row count
  top_data_list.[N].time
    number    collection time (Unix timestamp), unit: milliseconds
  top_data_list.[N].growth
    number    growth amount, unit MB
  total_count
    integer    Total count
  collect_timestamp
    integer    collection time (Unix timestamp), unit: milliseconds
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
