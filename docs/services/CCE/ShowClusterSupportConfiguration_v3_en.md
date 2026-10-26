# ShowClusterSupportConfiguration

This API is used to obtain the detailed configuration items supported by a cluster based on factors like the cluster version or type. It is specified during cluster creation.


- Service: CCE (CCE)
- API Version: v3
- Request: `GET /api/v3/clusters/configuration/detail`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --clusterID
    optional    string    query    **Definition** 
    Used to obtain the configuration items supported by a specified cluster version. 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --clusterType
    optional    string    query    **Definition** 
    Used to filter the cluster architecture. 
    **Constraints** 
    N/A 
    **Range** 
    - **ARM64**: Only the configuration items supported by the Kunpeng cluster are obtained. 
    
    **Default Value** 
    N/A
  --clusterVersion
    optional    string    query    **Definition** 
    Used to obtain the configuration items supported by a specified cluster version. 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --networkMode
    optional    string    query    **Definition** 
    Used to filter out the configuration items related to the cluster network model. 
    **Constraints** 
    N/A 
    **Range** 
    - **eni**: The configurations related to the Cloud Native 2.0 network model are filtered out. 
    
    **Default Value** 
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CCE ShowClusterSupportConfiguration/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CCE ShowClusterSupportConfiguration/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "clusterID": "value",
    "clusterType": "value",
    "clusterVersion": "value",
    "networkMode": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CCE ShowClusterSupportConfiguration/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
  "eni": [
    {
      "default": 10,
      "empty": false,
      "name": "nic-minimum-target",
      "schema": "network",
      "type": "str",
      "validAt": "immediately"
    },
    {
      "default": 2,
      "empty": false,
      "name": "nic-warm-target",
      "schema": "network",
      "type": "str",
      "validAt": "immediately"
    }
  ],
  "kube-apiserver": [
    {
      "default": 300,
      "empty": true,
      "name": "default-not-ready-toleration-seconds",
      "schema": "kubernetes",
      "type": "int",
      "validAt": "immediately"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
