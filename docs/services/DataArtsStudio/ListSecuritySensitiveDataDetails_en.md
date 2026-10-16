# ListSecuritySensitiveDataDetails

This API is used to query sensitive data discovery details.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v1/{{project_id}}/security/sensitive-data/result/details`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    workspace message
  --database_name
    optional    string    query    Database name
  --find_end_time
    optional    integer    query    Sensitive data discovery end time
  --find_start_time
    optional    integer    query    Sensitive data discovery start time
  --limit
    optional    integer    query    limit
  --marker
    optional    string    query    Marker used for pagination. Records whose IDs are greater than the value of this parameter are queried. Only forward pagination is supported. This parameter cannot be used together with the **offset** parameter.
  --offset
    optional    integer    query    offset
  --order_by
    optional    string    query    Sorting field. The value is **FIND_TIME**. (This parameter is valid only when **limit** and **offset** are used.)
  --order_by_asc
    optional    boolean    query    Whether the results are sorted in ascending order. (This parameter is valid only when the sorting parameter, **limit**, and **offset** are used.)
```

## Examples

1. Run `hcloud DataArtsStudio ListSecuritySensitiveDataDetails --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ListSecuritySensitiveDataDetails --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "database_name": "value",
    "find_end_time": 1,
    "find_start_time": 1,
    "limit": 1,
    "marker": "value",
    "offset": 1,
    "order_by": "value",
    "order_by_asc": true
  }
}
```

```bash
hcloud DataArtsStudio ListSecuritySensitiveDataDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Number of sensitive data discovery details
  content.[N].id
    integer    Unique ID, which is automatically generated
  content.[N].cluster_name
    string    Cluster name
  content.[N].database_name
    string    Database name
  content.[N].schema_name
    string    Schema name
  content.[N].table_name
    string    Table name
  content.[N].column_name
    string    Field name
  content.[N].rule_id
    string    Rule ID
  content.[N].active_flag
    integer    Whether the data is valid. **1**: valid; **2**: invalid; **3**: to be confirmed
  content.[N].classification_id
    string    Data security level ID
  content.[N].category_id
    string    Category ID
  content.[N].sync_time
    integer    Synchronization time
  content.[N].find_time
    integer    Last discovery time
  content.[N].task_id
    string    Task ID
  page_info.next_marker
    string    Address of the next page
  page_info.previous_marker
    string    Address of the previous page
  page_info.current_count
    integer    Number of records returned on this page
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "content": [
    {
      "active_flag": 3,
      "category_id": "095bb855999f4d2e9750d36eed15c041",
      "cluster_name": "jdbc:postgresql://127.0.0.1:8000",
      "column_name": "name",
      "database_name": "dls1",
      "find_time": 1747983301098,
      "id": 1,
      "rule_id": "8a94800b966bb1df01966be0c4c70007",
      "schema_name": "dls",
      "sync_time": null,
      "table_name": "dws_table",
      "task_id": "bb5497e75e65413e950c4d90cb2ff62d"
    }
  ],
  "page_info": null,
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLS.8222",
  "error_msg": "Invalid sorting parameter. Allowed parameters are:[find_time]"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
