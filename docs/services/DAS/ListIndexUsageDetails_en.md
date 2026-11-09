# ListIndexUsageDetails

get index usage detail list

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/index-usage/get-index-usage-detail-list`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --conditions.[N].field
    optional    string    body    field column
  --conditions.[N].max_value
    optional    number    body    max value
  --conditions.[N].min_value
    optional    number    body    min value
  --cur_page
    optional    integer    body    current page
  --object_name
    optional    string    body    table name
  --per_page
    optional    integer    body    page size
  --sort_asc
    optional    boolean    body    whether sorting is ascending
  --sort_field
    optional    string    body    Sort field
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ListIndexUsageDetails --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ListIndexUsageDetails --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "conditions": [
      {
        "field": "string",
        "max_value": 0,
        "min_value": 0
      }
    ],
    "cur_page": 1,
    "object_name": "table_name",
    "per_page": 10,
    "sort_asc": true,
    "sort_field": "table_name"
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
hcloud DAS ListIndexUsageDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  detail_list.[N].table_name
    string    table name
  detail_list.[N].index_name
    string    index name
  detail_list.[N].ix_type_desc
    string    index type description
  detail_list.[N].fragmentation_percentage
    number    fragmentation rate
  detail_list.[N].index_size_mb
    number    space size occupied by index (MB)
  detail_list.[N].maintenance_operation
    string    maintenance operation
  detail_list.[N].page_count
    integer    space pages occupied by index
  detail_list.[N].ix_seek_count
    integer    search count executed by user query
  detail_list.[N].ix_scan_count
    integer    scan count of user queries without using index
  detail_list.[N].ix_key_lookup_count
    integer    bookmark lookup count executed by user query
  detail_list.[N].ix_update_count
    integer    update count executed by user query
  detail_list.[N].seek_percentage
    number    lookup percentage
  detail_list.[N].scan_percentage
    number    scan percentage
  detail_list.[N].key_lookup_percentage
    number    bookmark lookup percentage
  detail_list.[N].update_percentage
    number    update percentage
  detail_list.[N].is_primary_key
    boolean    whether index is primary key
  detail_list.[N].is_disabled
    boolean    whether index is disabled
  detail_list.[N].column_list
    string    column
  detail_list.[N].fill_factor
    string    fill factor
  detail_list.[N].create_date
    integer    Creation time
  detail_list.[N].stats_last_updated
    integer    statistics update time
  total
    integer    Total count
  collect_time
    integer    collection time
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
