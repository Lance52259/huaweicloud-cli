# ShowClusterAssetStatistics

This API is used to query the number of cluster assets.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/cluster/asset/statistics`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID, which is used to filter assets in different enterprise projects. For details, see [Obtaining an Enterprise Project ID](hss_02_0027.xml).
    To query assets in all enterprise projects, set this parameter to **all_granted_eps**.
    **Constraints**
    You need to set this parameter only after the enterprise project function is enabled.
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    **0**: default enterprise project.
```

## Examples

```bash
hcloud HSS ShowClusterAssetStatistics --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  cluster_num
    integer    **Definition**
    Number of clusters.
    **Range**
    The value range is 0 to 65535.
  work_load_num
    integer    **Definition**
    Number of workloads.
    **Range**
    The value range is 0 to 65535.
  service_num
    integer    **Definition**
    Number of services.
    **Range**
    The value range is 0 to 65535.
  pod_num
    integer    **Definition**
    Number of pods.
    **Range**
    The value range is 0 to 65535.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cluster_num": 6,
  "pod_num": 6,
  "service_num": 1,
  "work_load_num": 12
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
