# ExecuteFlavorChange

Perform flavor change.
**Constraints**:
Pay-per-period clusters are not supported.

- Service: DWS (DWS)
- API Version: v2
- Request: `POST /v1/{{project_id}}/clusters/{{cluster_id}}/flavor`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    **Parameter Description**:
    Cluster ID. For details, see [Obtaining a Cluster ID](dws_02_00068.xml).
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    N/A.
  --target_flavor_id
    required    string    body    **Parameter Description**:
    Target flavor ID.
    **Value Range**:
    N/A.
  --change_mode
    optional    string    body    **Parameter Description**:
    Flavor change mode.
    **Constraints**:
    N/A.
    **Value Range**:
    online: online change mode;
    offline: offline change mode;
    **Default Value**:
    offline
  --force_backup
    optional    boolean    body    **Parameter Description**:
    Force backup. This field is deprecated and no longer takes effect.
    **Value Range**:
    N/A.
```

## Examples

1. Run `hcloud DWS ExecuteFlavorChange --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DWS ExecuteFlavorChange --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "change_mode": "value",
    "force_backup": true,
    "target_flavor_id": "value"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DWS ExecuteFlavorChange --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  
    object    Empty response for successful requests.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
