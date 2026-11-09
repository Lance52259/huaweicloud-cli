# ListDataobjectRelations

This API is used to query the associated data object list.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/{{dataclass_type}}/{{data_object_id}}/{{related_dataclass_type}}/search`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --data_object_id
    required    string    path    ID of the associated data object.
  --dataclass_type
    required    string    path    Data class the association subject data object belongs to. The value must be plural and written in lowercase, for example, "alerts" and "incidents".
  --related_dataclass_type
    required    string    path    Data class the associated data object belongs to. The value must be plural and written in lowercase, for example, "alerts" and "incidents".
  --workspace_id
    required    string    path    **Definition**
    Workspace ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --condition.conditions.[N].data.[N]
    optional    array<string>    body    Expression content.
  --condition.conditions.[N].name
    optional    string    body    Expression name.
  --condition.logics.[N]
    optional    array<string>    body    Expression name.
  --from_date
    optional    string    body    Search start time, for example, 2023-02-20T00:00:00.000Z.
  --limit
    optional    integer    body    The number of records on each page.
  --offset
    optional    integer    body    Offset.
  --order
    optional    string    body    Sorting order. Options: **DESC** and **ASC**.
  --sort_by
    optional    string    body    Sorting field: create_time | update_time
  --to_date
    optional    string    body    Search end time, for example, 2023-02-27T23:59:59.999Z.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster ListDataobjectRelations/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ListDataobjectRelations/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "condition": {
      "conditions": [
        {
          "data": [
            {}
          ],
          "name": "title"
        }
      ],
      "logics": [
        {}
      ]
    },
    "from_date": "2023-02-20T00:00:00.000Z",
    "limit": 10,
    "offset": 0,
    "order": "DESC",
    "sort_by": "create_time",
    "to_date": "2023-02-27T23:59:59.999Z"
  },
  "path": {
    "data_object_id": "value",
    "dataclass_type": "value",
    "project_id": "value",
    "related_dataclass_type": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster ListDataobjectRelations/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    Error code.
  message
    string    Error message.
  total
    integer    Total number.
  size
    integer    Page size.
  page
    integer    Page number.
  success
    boolean    Successful or not.
  data.[N].create_time
    string    Recording time, in the ISO 8601 format of "YYYY-MM-DDTHH:mm:ss.ms+Time zone". Time zone refers to where the incident occurred. If this parameter cannot be parsed, the default time zone GMT+8 is used.
  data.[N].data_object
    object    Data object.
  data.[N].dataclass_ref.id
    string    Unique identifier of a data class. The value is in UUID format and can contain a maximum of 36 characters.
  data.[N].dataclass_ref.name
    string    Data class name.
  data.[N].format_version
    integer    Format version.
  data.[N].id
    string    Unique identifier of an incident. The value is in UUID format and can contain a maximum of 36 characters.
  data.[N].project_id
    string    ID of the current project.
  data.[N].update_time
    string    Update time, in the ISO 8601 format of "YYYY-MM-DDTHH:mm:ss.ms+Time zone". Time zone refers to where the incident occurred. If this parameter cannot be parsed, the default time zone GMT+8 is used.
  data.[N].version
    integer    Version.
  data.[N].workspace_id
    string    ID of the current workspace.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "00000000",
  "data": [
    {
      "create_time": "2023-02-25T12:00:29.623Z+0800",
      "data_object": {
        "id": "28f61af50fc9452aa0ed5ea25c3cc3d3",
        "title": "demo_title"
      },
      "dataclass_ref": {
        "id": "909494e3-558e-46b6-a9eb-07a8e18ca621",
        "name": "Alert"
      },
      "format_version": 1,
      "id": "909494e3-558e-46b6-a9eb-07a8e18ca621",
      "project_id": "909494e3-558e-46b6-a9eb-07a8e18ca626",
      "update_time": "2023-02-27T20:28:53.001Z+0800",
      "version": 0,
      "workspace_id": "909494e3-558e-46b6-a9eb-07a8e18ca624"
    }
  ],
  "message": "message",
  "page": 0,
  "size": 10,
  "success": true,
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "code": "SecMaster.20040001",
  "message": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
