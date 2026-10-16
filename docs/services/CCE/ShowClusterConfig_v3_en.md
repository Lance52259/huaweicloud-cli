# ShowClusterConfig

This API is used to obtain LTS configurations reported by the cluster components.

- Service: CCE (CCE)
- API Version: v3
- Request: `GET /api/v3/projects/{{project_id}}/cluster/{{cluster_id}}/log-configs`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID. For details about how to obtain the value, see [How to Obtain Parameters in the API URI](cce_02_0271.xml).
  --type
    optional    string    query    **Definition** 
    Component type. If this parameter is not specified, all component types will be obtained. 
    
    **Constraints** 
    The value can be **control**, **audit**, or **system-addon**. 
    
    **Range** 
    - **control**: specifies the logs of the control plane components. 
    - **audit**: specifies the audit logs on the control plane. 
    - **system-addon**: specifies the logs of the system add-ons. 
    
    **Default Value** 
    N/A
```

## Examples

```bash
hcloud CCE ShowClusterConfig/v3 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  ttl_in_days
    integer    **Definition** 
    Storage duration (in days). 
    **Constraints** 
    N/A 
    **Range** 
    0-30 
    **Default Value** 
    N/A
  log_configs.[N].name
    string    **Definition** 
    Log type **Constraints** The value must be **kube-apiserver**, **kube-controller-manager**, **kube-scheduler**, **audit**, or a system add-on name. 
    **Range** 
    - **kube-apiserver**: The kube-apiserver logs will be collected. 
    - **kube-controller-manager**: The kube-controller-manager logs will be collected. 
    - **kube-scheduler**: The kube-scheduler logs will be collected. 
    - **audit**: The audit logs will be collected. 
    - *System add-on name*: The system add-on logs will be collected. 
    
    **Default Value** 
    N/A
  log_configs.[N].enable
    boolean    **Definition** 
    Whether to enable log collection. 
    **Constraints**
    N/A 
    **Range** 
    - **true**: Log collection is enabled. 
    - **false**: Log collection is disabled.
    
     **Default Value** 
    N/A
  log_configs.[N].type
    string    **Definition** 
    Component type. The value can be **control**, **audit**, or **system-addon**. 
    **Constraints** 
    - This parameter is returned only when the component type is **system-addon**. 
    - This parameter must be set to **system-addon** when the API for configuring cluster logs is used to update parameters and system add-on logs need to be collected. 
    
    **Range** 
    - **control**: specifies the logs of the control plane components. 
    - **audit**: specifies the audit logs on the control plane. 
    - **system-addon**: specifies the logs of the system add-ons. 
    
    **Default Value** 
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "log_configs": [
    {
      "enable": true,
      "name": "volcano"
    },
    {
      "enable": false,
      "name": "coredns"
    },
    {
      "enable": false,
      "name": "everest"
    }
  ],
  "ttl_in_days": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
