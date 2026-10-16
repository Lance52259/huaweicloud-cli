# PatchNodeConfig

This API is used to update custom node configurations of a resource pool.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `PATCH /v2/{{project_id}}/pools/{{pool_name}}/node-config`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --pool_name
    required    string    path    Pool name.
  --spec.configs
    optional    string    body    **Definition**: Configuration to be updated.
    **Constraints**: N/A.
```

## Examples

```bash
hcloud ModelArts PatchNodeConfig --cli-profile=profileName --project_id=value --pool_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  apiVersion
    string    **Definition**: The value is fixed at **v2**.
    **Range**: N/A.
  kind
    string    **Definition**: The value is fixed at **NodeConfig**.
    **Range**: N/A.
  metadata.name
    string    **Definition**: The value is fixed at **node-config**.
    **Range**: N/A.
  spec.configs
    object    **Definition**: Custom node configurations, including binding cores to nodes, enabling cache clearing, and enabling transparent huge pages currently.
    "configs": {
    			 "cpu_manager": {
    				 "mode": "static/none" //**static** indicates to enable core binding, and **none** indicates to disable core binding.
    			 },
    			 "drop_cache": {
    				 "mode": "enable/disable" //**enable** indicates to enable cache clearing.
    			 },
    			 "transparent_hugepage": {
    				 "mode": "always/madvise/never" //**always** indicates to enable transparent huge pages, **never** indicates to disable transparent huge pages, and **madvice** indicates that the system determines whether to enable this function.
    			 }
    }
  status.phase
    string    **Definition**: Status of the plugin instance.
    **Range**:
    - **Pending**: The plugin is being installed.
    - **Running**: All of the plugin instances are running. This specifies that the plugin runs properly.
    - **Updating**: The plugin is being updated.
    - **Abnormal**: The plugin instances are abnormal and the plugin cannot be used. You can click the status to view the failure cause.
    - **Deleting**: The plugin is being deleted.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"{     \"apiVersion\": \"v2\",     \"kind\": \"NodeConfig\",     \"metadata\": {         \"name\": \"node-config\"     },     \"spec\": {         \"configs\": {             \"cpu_manager\": {                 \"mode\": \"static/none\"             },             \"drop_cache\": {                 \"mode\": \"enable/disable\"             },             \"transparent_hugepage\": {                 \"mode\": \"always/madvise/never\"             }         }     },     \"status\": {         \"phase\": \"Updating\"     } }"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
