# RevokeKubernetesClusterCert

This API is used to revoke an access certificate of a specified cluster. 
> Once the cluster certificate is revoked, the certificate applicant will no longer be able to use the downloaded certificate and kubectl configuration files to access the cluster. However, the applicant can simply download the files again and use the newly downloaded ones to regain access.


- Service: CCE (CCE)
- API Version: v3
- Request: `POST /api/v3/projects/{{project_id}}/clusters/{{cluster_id}}/clustercertrevoke`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID. For details about how to obtain the value, see [How to Obtain Parameters in the API URI](cce_02_0271.xml).
  --agencyId
    optional    string    body    **Definition** 
    Agency ID. For details about how to obtain the ID, see the constraints of this API. 
    **Constraints** 
    This parameter is mutually exclusive with **userId**. Specify either of them. 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --userId
    optional    string    body    **Definition** 
    User ID. For details about how to obtain the ID, see the constraints of this API. 
    **Constraints** 
    This parameter is mutually exclusive with **agencyId**. Specify either of them. 
    **Range**
    N/A
    **Default Value** 
    N/A
```

## Examples

```bash
hcloud CCE RevokeKubernetesClusterCert/v3 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
