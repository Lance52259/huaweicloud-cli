# UpdateClusterLogConfig

This API is used to select the master node components whose logs are reported to LTS.

- Service: CCE (CCE)
- API Version: v3
- Request: `PUT /api/v3/projects/{{project_id}}/cluster/{{cluster_id}}/log-configs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID. For details about how to obtain the value, see [How to Obtain Parameters in the API URI](cce_02_0271.xml).
  --log_configs.[N].enable
    optional    boolean    body    **Definition** 
    Whether to enable log collection. 
    **Constraints**
    N/A 
    **Range** 
    - **true**: Log collection is enabled. 
    - **false**: Log collection is disabled.
    
     **Default Value** 
    N/A
  --log_configs.[N].name
    optional    string    body    **Definition** 
    Log type **Constraints** The value must be **kube-apiserver**, **kube-controller-manager**, **kube-scheduler**, **audit**, or a system add-on name. 
    **Range** 
    - **kube-apiserver**: The kube-apiserver logs will be collected. 
    - **kube-controller-manager**: The kube-controller-manager logs will be collected. 
    - **kube-scheduler**: The kube-scheduler logs will be collected. 
    - **audit**: The audit logs will be collected. 
    - *System add-on name*: The system add-on logs will be collected. 
    
    **Default Value** 
    N/A
  --log_configs.[N].type
    optional    string    body    **Definition** 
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
  --ttl_in_days
    optional    integer    body    **Definition** 
    Storage duration (in days). 
    **Constraints** 
    N/A 
    **Range** 
    0-30 
    **Default Value** 
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CCE UpdateClusterLogConfig/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CCE UpdateClusterLogConfig/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "log_configs": [
      {
        "enable": false,
        "name": "audit",
        "type": "system-addon"
      }
    ],
    "ttl_in_days": 7
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CCE UpdateClusterLogConfig/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
      "name": "kube-apiserver"
    },
    {
      "enable": false,
      "name": "kube-controller-manager"
    },
    {
      "enable": false,
      "name": "kube-scheduler"
    },
    {
      "enable": true,
      "name": "volcano",
      "type": "system-addon"
    },
    {
      "enable": false,
      "name": "coredns",
      "type": "system-addon"
    },
    {
      "enable": false,
      "name": "everest",
      "type": "system-addon"
    }
  ],
  "ttl_in_days": 7
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
