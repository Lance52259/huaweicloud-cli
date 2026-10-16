# CreateDeploymentGroup

Create a host cluster in the project. This interface will no longer be maintained after September 30, 2024. You are advised to use the CreateHostCluster interface of the new version.

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `POST /v2/host-groups`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --name
    required    string    body    Host Cluster Name
  --os
    required    string    body    Operation system: windows|linux
  --project_id
    required    string    body    Project ID
  --region_name
    required    string    body    Specifies the site information.
  --description
    optional    string    body    Description
  --is_proxy_mode
    optional    integer    body    Indicates whether the host-cluster is proxy mode, 1:true; 0:false
  --slave_cluster_id
    optional    string    body    ID of the slave cluster. If the default value is null, the default slave cluster is used. If the slave cluster is customized, the slave cluster ID is used.
```

## Examples

1. Run `hcloud CodeArtsDeploy CreateDeploymentGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsDeploy CreateDeploymentGroup --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "description": "value",
    "is_proxy_mode": 1,
    "name": "value",
    "os": "value",
    "project_id": "value",
    "region_name": "value",
    "slave_cluster_id": "value"
  }
}
```

```bash
hcloud CodeArtsDeploy CreateDeploymentGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  group_id
    string    List of host cluster IDs.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "group_id": "f3938bd63e354d2bb9d9cf7b5dc3bf95"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
