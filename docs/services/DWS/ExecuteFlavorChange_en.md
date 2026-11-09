# ExecuteFlavorChange

Perform flavor change.
**Constraints**:
Pay-per-period clusters are not supported.

- Service: DWS (DWS)
- API Version: v2
- Request: `POST /v1/{{project_id}}/clusters/{{cluster_id}}/flavor`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DWS ExecuteFlavorChange --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DWS ExecuteFlavorChange --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "change_mode": "offline",
    "force_backup": true,
    "target_flavor_id": "string"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DWS ExecuteFlavorChange --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
