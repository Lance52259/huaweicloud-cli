# ShowAutopilotClusterConfig

This API is used to obtain LTS configurations reported by cluster components.

- Service: CCE (CCE)
- API Version: v3
- Request: `GET /autopilot/v3/projects/{{project_id}}/cluster/{{cluster_id}}/log-configs`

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
    None
```

## Examples

```bash
hcloud CCE ShowAutopilotClusterConfig/v3 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  ttl_in_days
    integer    Storage duration.
  log_configs.[N].name
    string    Log type.
  log_configs.[N].enable
    boolean    Whether to enable log collection.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "log_configs": [
    {
      "enable": false,
      "name": "coredns"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
