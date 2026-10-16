# ShowColumnInfos

This API is used to query the column information (column mapping and column filtering) of an object.

- Service: DRS (DRS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/job/{{job_id}}/column-info`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --job_id
    required    string    path    Task ID.
  --refresh
    required    boolean    body    Whether to obtain column information from the node again.
  --object_ids.[N]
    optional    array<string>    body    Object information of the column.
```

## Examples

1. Run `hcloud DRS ShowColumnInfos/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS ShowColumnInfos/v5 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "object_ids": [
      {}
    ],
    "refresh": true
  },
  "path": {
    "job_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DRS ShowColumnInfos/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  column_map_infos.[N].object_id
    string    Object ID.
  column_map_infos.[N].column_info_lists.[N].column_name
    string    Column name.
  column_map_infos.[N].column_info_lists.[N].column_type
    string    Column type.
  column_map_infos.[N].column_info_lists.[N].key_type
    string    Key type of the column.
  column_map_infos.[N].column_info_lists.[N].column_mapped_name
    string    Mapped column name.
  column_map_infos.[N].column_info_lists.[N].status
    boolean    Whether to filter the column.
  column_map_infos.[N].column_info_lists.[N].partition
    boolean    Whether to specify **partitionKey** for the column.
  object_with_column_infos.[N].id
    string    Node ID.
  object_with_column_infos.[N].parent_id
    string    Parent node ID.
  object_with_column_infos.[N].type
    string    Node type.
  object_with_column_infos.[N].name
    string    Node name.
  object_with_column_infos.[N].alias_name
    string    Node alias.
  object_with_column_infos.[N].notices.[N]
    array<string>    Prompt information. For example, a message indicates that there are too many tables in the database.
  object_with_column_infos.[N].extend_info
    string    Extended information: For example, a message indicates whether there is data and whether the structure exists in the destination database.
  object_with_column_infos.[N].is_support_expand
    boolean    Whether the query can be expanded.
  object_with_column_infos.[N].has_column_info
    boolean    Whether there is column information.
  object_with_column_infos.[N].is_preset
    boolean    Preset or not.
  object_with_column_infos.[N].token_count
    string    Number of tokens.
  object_with_column_infos.[N].is_sent
    boolean    Whether information has been delivered to the node.
  object_with_column_infos.[N].sent_alias_name
    string    Alias of the node to which information is delivered.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "column_map_infos": [
    {
      "column_info_lists": [
        {
          "column_mapped_name": null,
          "column_name": "id",
          "column_type": "int unsigned",
          "partition": false,
          "primary_key_or_unique_index": "PRI",
          "status": true
        }
      ],
      "object_id": "test-*-*-test2"
    }
  ],
  "object_with_column_infos": []
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DRS.10000001",
  "error_msg": "Failed."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
