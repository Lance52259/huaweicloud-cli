# UpgradeCore

This API is used to upgrade Elasticsearch from an earlier version to a later version or the same version.

- Service: CSS (CSS)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/inst-type/{{inst_type}}/image/upgrade`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    ID of the cluster to be upgraded.
  --inst_type
    required    string    path    Type of the node to be upgraded. Currently, its value can only be **all**.
  --agency
    required    string    body    Agency name. You can create an agency to allow CSS to call other cloud services.
  --indices_backup_check
    required    boolean    body    Whether to perform backup verification.
    - **true**
    - **false**
  --target_image_id
    required    string    body    ID of the target image version.
  --upgrade_type
    required    string    body    Upgrade type.
    - **same**: upgrade to the same version
    - **cross**: upgrade to a different version
  --batch_size
    optional    integer    body    Data node migration data concurrency.
  --cluster_load_check
    optional    boolean    body    -
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CSS UpgradeCore/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSS UpgradeCore/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "agency": "css-test-agency",
    "batch_size": 0,
    "cluster_load_check": true,
    "indices_backup_check": true,
    "target_image_id": "{target_image_id}",
    "upgrade_type": "same"
  },
  "path": {
    "cluster_id": "value",
    "inst_type": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CSS UpgradeCore/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
