# DeletePodIdentityAssociation

The API is used to delete a pod-identity association

- Service: CCE (CCE)
- API Version: v3
- Request: `DELETE /api/v3/projects/{{project_id}}/clusters/{{cluster_id}}/pod-identity-associations/{{association_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --association_id
    required    string    path    **Definition** 
    Pod-identity association ID. For details about how to obtain the value, see [How to Obtain Parameters in the API URI](cce_02_0271.xml).
    **Constraints** 
    N/A 
    **Range**
    N/A 
    **Default Value** 
    N/A
  --cluster_id
    required    string    path    Cluster ID. For details about how to obtain the value, see [How to Obtain Parameters in the API URI](cce_02_0271.xml).
```

## Examples

```bash
hcloud CCE DeletePodIdentityAssociation/v3 --cli-profile=profileName --project_id=value --association_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
