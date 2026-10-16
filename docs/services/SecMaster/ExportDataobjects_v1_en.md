# ExportDataobjects

This API is used to export data objects.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/{{dataclass_name}}/export`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --dataclass_name
    required    string    path    Name of the data class the association subject data object belongs to. The value must be plural and written in lowercase, for example, "alerts" and "incidents".
  --workspace_id
    required    string    path    **Definition**
    Workspace ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --action
    optional    string    body    Export action. **exportDataObject**: exports data. **exportTemplate**: exports a template.
  --data_object_filters_form.condition.conditions.[N].data.[N]
    optional    array<string>    body    Expression content.
  --data_object_filters_form.condition.conditions.[N].name
    optional    string    body    Expression name.
  --data_object_filters_form.condition.logics.[N]
    optional    array<string>    body    Expression name.
  --data_object_filters_form.from_date
    optional    string    body    Search start time, for example, 2023-02-20T00:00:00.000Z.
  --data_object_filters_form.limit
    optional    integer    body    The number of records on each page.
  --data_object_filters_form.offset
    optional    integer    body    Offset.
  --data_object_filters_form.order
    optional    string    body    Sorting order. Options: **DESC** and **ASC**.
  --data_object_filters_form.sort_by
    optional    string    body    Sorting field: create_time | update_time
  --data_object_filters_form.to_date
    optional    string    body    Search end time, for example, 2023-02-27T23:59:59.999Z.
  --title.[N]
    optional    array<string>    body    Exported fields.
```

## Examples

1. Run `hcloud SecMaster ExportDataobjects/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ExportDataobjects/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "action": "value",
    "data_object_filters_form": {
      "condition": {
        "conditions": [
          {
            "data": [
              {}
            ],
            "name": "value"
          }
        ],
        "logics": [
          {}
        ]
      },
      "from_date": "value",
      "limit": 1,
      "offset": 1,
      "order": "value",
      "sort_by": "value",
      "to_date": "value"
    },
    "title": [
      {}
    ]
  },
  "path": {
    "dataclass_name": "value",
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud SecMaster ExportDataobjects/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP 400)

```json
{
  "code": "SecMaster.20040001",
  "message": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
