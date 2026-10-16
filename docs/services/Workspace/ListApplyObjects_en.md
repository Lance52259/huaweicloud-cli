# ListApplyObjects

Lists application objects of a specified policy by page.
- Fuzzy match by application object name is supported.
- Exact match by policy ID is supported.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/upgrade-strategy/{{strategy_id}}/apply-objects`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --strategy_id
    required    string    path    Policy ID for exact match.
  --limit
    optional    integer    query    Number of records on each page. The default value is **10**, and the maximum value is **100**.
  --object_name
    optional    string    query    Application object name (fuzzy search is supported).
  --object_type
    optional    string    query    Application object type. The value can be **DESKTOP**, **ALL_DESKTOPS**, **DESKTOP_POOL**, **DESKTOP_TAG**, **ALL_USERS**, **USER**, or **USER_GROUP**.
  --offset
    optional    integer    query    Offset. The default value is **0**.
```

## Examples

1. Run `hcloud Workspace ListApplyObjects --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListApplyObjects --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value",
    "strategy_id": "value"
  },
  "query": {
    "limit": 1,
    "object_name": "value",
    "object_type": "value",
    "offset": 1
  }
}
```

```bash
hcloud Workspace ListApplyObjects --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Total quantity.
  apply_objects.[N].id
    string    id
  apply_objects.[N].object_id
    string    Object ID.
  apply_objects.[N].object_type
    string    Object type.
  apply_objects.[N].object_name
    string    Object name.
  apply_objects.[N].object_domain
    string    Domain name (user).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apply_objects": [
    {
      "id": "id-001",
      "object_domain": "wks.com",
      "object_id": "desktop-001",
      "object_name": "Test Desktop 1",
      "object_type": "DESKTOP"
    }
  ],
  "total_count": 10
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
