# UpdateClusterLongAkskConfig

This API is used to update the global OBS access secret of a cluster.

- Service: CCE (CCE)
- API Version: v3
- Request: `PUT /api/v3/projects/{{project_id}}/clusters/{{cluster_id}}/longaksk/config`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID. For details about how to obtain the value, see [How to Obtain Parameters in the API URI](cce_02_0271.xml).
  --enableLongAKSK
    required    boolean    body    **Definition**: 
    Whether to enable the global OBS access secret. If this option is enabled, the **paas.longaksk** secret will be created in the **kube-system** namespace of the cluster. If this option is disabled, the secret will be deleted. 
    **Constraints**: 
    N/A 
    **Options**: 
    - **false**: The global OBS access secret is disabled. 
    - **true**: The global OBS access secret is enabled. 
    
    **Default value**: 
    N/A
```

## Examples

```bash
hcloud CCE UpdateClusterLongAkskConfig/v3 --cli-profile=profileName --project_id=value --cluster_id=value --enableLongAKSK=true
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
