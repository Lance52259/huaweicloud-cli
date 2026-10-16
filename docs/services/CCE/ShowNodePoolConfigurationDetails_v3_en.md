# ShowNodePoolConfigurationDetails

This API is used to obtain the parameters that can be configured in a specified CCE node pool.

- Service: CCE (CCE)
- API Version: v3
- Request: `GET /api/v3/projects/{{project_id}}/clusters/{{cluster_id}}/nodepools/{{nodepool_id}}/configuration/detail`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID. For details about how to obtain the value, see [How to Obtain Parameters in the API URI](cce_02_0271.xml).
  --nodepool_id
    required    string    path    Node pool ID.
```

## Examples

```bash
hcloud CCE ShowNodePoolConfigurationDetails/v3 --cli-profile=profileName --project_id=value --cluster_id=value --nodepool_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  {*}.[N].name
    string    **Definition** 
    Parameter name 
    **Range** 
    N/A
  {*}.[N].default
    object    **Definition** 
    Default parameter value. If this parameter is not specified, the default value will take effect. The returned parameter can be of integer, string, or Boolean type. 
    **Range** 
    N/A
  {*}.[N].validAt
    string    **Definition** 
    How parameters will take effect 
    **Range** 
    - **static**: The parameters take effect during the cluster or node pool creation and cannot be changed later. 
    - **immediately**: The parameters can be modified during the cluster or node pool running, and the modification takes effect immediately.
  {*}.[N].empty
    boolean    **Definition** 
    Whether a configuration item can be empty 
    **Range** 
    - **true**: If the configuration item is empty, the default value is not used. The value remains empty. 
    - **false**: If the configuration item is empty, the default value is used.
  {*}.[N].schema
    string    **Definition** 
    Parameter category 
    **Range** 
    N/A
  {*}.[N].type
    string    **Definition** 
    Value type 
    **Range** 
    - **str**: character string 
    - **int**: integer 
    - **float**: floating point
    - **bool**: Boolean
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "kubelet": [
    {
      "default": 300,
      "empty": false,
      "name": "kube-api-qps",
      "schema": "",
      "type": "float",
      "validAt": "immediately"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
