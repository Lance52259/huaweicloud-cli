# ListDatabaseObjects

Query Database object list

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/connections/{{connection_id}}/get-db-obj-list`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connection_id
    required    string    path    Connection ID
  --end_at
    required    integer    query    End time (Unix timestamp), in milliseconds
  --page_num
    required    integer    query    Page number
  --page_size
    required    integer    query    Number of records per page
  --start_at
    required    integer    query    Start time (Unix timestamp), in milliseconds
  --cur_page
    optional    string    query    -
  --db_id
    optional    string    query    Database ID
  --db_name
    optional    string    query    Database name
  --extra_order
    optional    string    query    Extra sort order
  --extra_order_by
    optional    string    query    Extra sort field
  --is_sys
    optional    string    query    Whether system object
  --keywords
    optional    string    query    -
  --node_id
    optional    string    query    Node ID
  --node_type
    optional    string    query    Node type
  --obj_name
    optional    string    query    -
  --obj_sub_type
    optional    string    query    Object subtype
  --obj_type
    optional    string    query    Object type
  --order
    optional    string    query    Sort order (asc/desc)
  --order_by
    optional    string    query    Sort field
  --per_page
    optional    string    query    -
  --ret_type
    optional    string    query    Return type
  --schema_name
    optional    string    query    Schema name
  --table_id
    optional    string    query    Table ID
  --table_name
    optional    string    query    Table name
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ListDatabaseObjects --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ListDatabaseObjects --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "connection_id": "value",
    "project_id": "value"
  },
  "query": {
    "cur_page": "value",
    "db_id": "value",
    "db_name": "value",
    "end_at": 1,
    "extra_order": "value",
    "extra_order_by": "value",
    "is_sys": "value",
    "keywords": "value",
    "node_id": "value",
    "node_type": "value",
    "obj_name": "value",
    "obj_sub_type": "value",
    "obj_type": "value",
    "order": "value",
    "order_by": "value",
    "page_num": 1,
    "page_size": 1,
    "per_page": "value",
    "ret_type": "value",
    "schema_name": "value",
    "start_at": 1,
    "table_id": "value",
    "table_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS ListDatabaseObjects --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data
    object    Database Information list
  total
    integer    List size
  object_type
    string    Object type
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
