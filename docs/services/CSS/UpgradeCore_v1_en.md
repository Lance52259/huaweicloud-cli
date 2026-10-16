# UpgradeCore

This API is used to upgrade Elasticsearch from an earlier version to a later version or the same version.

- Service: CSS (CSS)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/inst-type/{{inst_type}}/image/upgrade`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud CSS UpgradeCore/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSS UpgradeCore/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "agency": "value",
    "batch_size": 1,
    "cluster_load_check": true,
    "indices_backup_check": true,
    "target_image_id": "value",
    "upgrade_type": "value"
  },
  "path": {
    "cluster_id": "value",
    "inst_type": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CSS UpgradeCore/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
