# DeleteDataclassType

This API is used to delete a data class type.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/dataclasses/{{dataclass_id}}/types`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --dataclass_id
    required    string    path    Unique ID of a data class.
  --workspace_id
    required    string    path    **Definition**
    Workspace ID.
    **Range**
    N/A
  --ids.[N]
    required    array<string>    body    Deleted IDs.
  --is_delete
    required    boolean    body    Whether to delete. **true**: delete; **false**: not delete.
```

## Examples

1. Run `hcloud SecMaster DeleteDataclassType/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster DeleteDataclassType/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "ids": [
      {}
    ],
    "is_delete": true
  },
  "path": {
    "dataclass_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud SecMaster DeleteDataclassType/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  [N].type
    string    Associated resource type. The options are DPE, ALERT_RULE, and DATAOBJECT.
  [N].count
    integer    Number of associations.
  [N].detail_url
    string    Associated resource link.
  [N].data.[N].name
    string    Association item name.
  [N].data.[N].id
    string    Associated item ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "count": 1,
    "data": [
      {
        "id": "3434345456wdg243adfg3w4rts",
        "name": "name"
      }
    ],
    "detail_url": "",
    "type": "DPE"
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
