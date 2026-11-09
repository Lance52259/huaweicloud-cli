# UpdateNodePoolConfiguration

This API is used to change the values of parameter configurations of a node pool in the CCE cluster.

- Service: CCE (CCE)
- API Version: v3
- Request: `PUT /api/v3/projects/{{project_id}}/clusters/{{cluster_id}}/nodepools/{{nodepool_id}}/configuration`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID. For details about how to obtain the value, see [How to Obtain Parameters in the API URI](cce_02_0271.xml).
  --nodepool_id
    required    string    path    **Details**: 
    Node pool ID. For details about how to obtain the ID, see [How to Obtain Parameters in the API URI](cce_02_0271.xml). 
    **Constraints**: 
    None 
    **Options**: 
    Cluster IDs **Default value**: 
    N/A
  --apiVersion
    required    string    body    **Definition**
    API version. The value is fixed at **v3**.
    **Constraints**
    The value is fixed.
    **Range**
    - **v3**
    
    **Default Value**
    v3
  --kind
    required    string    body    **Definition**
    API type. The value is fixed at **Configuration**.
    **Constraints**
    The value is fixed.
    **Range**
    - **Configuration**
    
    **Default Value**
    Configuration
  --metadata.name
    required    string    body    **Definition**
    Configuration name
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --metadata.labels.{*}
    optional    string    body    **Definition**
    A configuration label in a key-value pair.
    - **Key**: The key must contain 1 to 63 characters that start with a letter or digit. Only letters, digits, hyphens (-), underscores (_), and periods (.) are allowed. A DNS subdomain can be prefixed to a key, for example, **example.com/my-key**, and contain a maximum of 253 characters.
    - **Value**: The value can be left empty or contain 1 to 63 characters that start and end with a letter or digit. Only letters, digits, hyphens (-), underscores (_), and periods (.) are allowed.
    Example: "foo": "bar"
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --spec.packages.[N].configurations.[N].name
    optional    string    body    **Definition**: 
    Component configuration parameters. 
    
    [For details about the components and parameters that can be configured for the current cluster, see [Modifying CCE Cluster Configurations](https://support.huaweicloud.com/en-us/usermanual-cce/cce_10_0213.html). For details about the components and parameters that can be configured for the current node pool, see [Modifying Node Pool Configurations](https://support.huaweicloud.com/en-us/usermanual-cce/cce_10_0652.html).](tag:hws) 
    [For details about the components and parameters that can be configured for the current cluster, see [Modifying CCE Cluster Configurations](https://support.huaweicloud.com/intl/en-us/usermanual-cce/cce_10_0213.html). For details about the components and parameters that can be configured for the current node pool, see [Modifying Node Pool Configurations](https://support.huaweicloud.com/intl/en-us/usermanual-cce/cce_10_0652.html).](tag:hws_hk) 
    **Constraints**: 
    If you specify a component or parameter that is not supported, the configuration item will be ignored. 
    **Options**: 
    N/A 
    **Default value**: 
    N/A
  --spec.packages.[N].configurations.[N].value
    optional    object    body    **Definition**: 
    Component configuration parameters. 
    
    [For details about the components and parameters that can be configured for the current cluster, see [Modifying CCE Cluster Configurations](https://support.huaweicloud.com/en-us/usermanual-cce/cce_10_0213.html). For details about the components and parameters that can be configured for the current node pool, see [Modifying Node Pool Configurations](https://support.huaweicloud.com/en-us/usermanual-cce/cce_10_0652.html).](tag:hws) 
    [For details about the components and parameters that can be configured for the current cluster, see [Modifying CCE Cluster Configurations](https://support.huaweicloud.com/intl/en-us/usermanual-cce/cce_10_0213.html). For details about the components and parameters that can be configured for the current node pool, see [Modifying Node Pool Configurations](https://support.huaweicloud.com/intl/en-us/usermanual-cce/cce_10_0652.html).](tag:hws_hk) 
    **Constraints**: 
    If you specify a component or parameter that is not supported, the configuration item will be ignored. 
    **Options**: 
    N/A 
    **Default value**: 
    N/A
  --spec.packages.[N].name
    optional    string    body    **Definition**
    Component name
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CCE UpdateNodePoolConfiguration/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CCE UpdateNodePoolConfiguration/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "apiVersion": "string",
    "kind": "string",
    "metadata": {
      "labels": {
        "{*}": "value"
      },
      "name": "string"
    },
    "spec": {
      "packages": [
        {
          "configurations": [
            {
              "name": "string",
              "value": {}
            }
          ],
          "name": "string"
        }
      ]
    }
  },
  "path": {
    "cluster_id": "value",
    "nodepool_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CCE UpdateNodePoolConfiguration/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  apiVersion
    string    **Definition**
    API version. The value is fixed at **v3**.
    **Constraints**
    The value is fixed.
    **Range**
    - **v3**
    
    **Default Value**
    v3
  kind
    string    **Definition**
    API type. The value is fixed at **Configuration**.
    **Constraints**
    The value is fixed.
    **Range**
    - **Configuration**
    
    **Default Value**
    Configuration
  metadata.name
    string    **Definition**
    Configuration name
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  metadata.labels.{*}
    string    **Definition**
    A configuration label in a key-value pair.
    - **Key**: The key must contain 1 to 63 characters that start with a letter or digit. Only letters, digits, hyphens (-), underscores (_), and periods (.) are allowed. A DNS subdomain can be prefixed to a key, for example, **example.com/my-key**, and contain a maximum of 253 characters.
    - **Value**: The value can be left empty or contain 1 to 63 characters that start and end with a letter or digit. Only letters, digits, hyphens (-), underscores (_), and periods (.) are allowed.
    Example: "foo": "bar"
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  spec.packages.[N].name
    string    **Definition**
    Component name
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  spec.packages.[N].configurations.[N].name
    string    **Definition**: 
    Component configuration parameters. 
    
    [For details about the components and parameters that can be configured for the current cluster, see [Modifying CCE Cluster Configurations](https://support.huaweicloud.com/en-us/usermanual-cce/cce_10_0213.html). For details about the components and parameters that can be configured for the current node pool, see [Modifying Node Pool Configurations](https://support.huaweicloud.com/en-us/usermanual-cce/cce_10_0652.html).](tag:hws) 
    [For details about the components and parameters that can be configured for the current cluster, see [Modifying CCE Cluster Configurations](https://support.huaweicloud.com/intl/en-us/usermanual-cce/cce_10_0213.html). For details about the components and parameters that can be configured for the current node pool, see [Modifying Node Pool Configurations](https://support.huaweicloud.com/intl/en-us/usermanual-cce/cce_10_0652.html).](tag:hws_hk) 
    **Constraints**: 
    If you specify a component or parameter that is not supported, the configuration item will be ignored. 
    **Options**: 
    N/A 
    **Default value**: 
    N/A
  spec.packages.[N].configurations.[N].value
    object    **Definition**: 
    Component configuration parameters. 
    
    [For details about the components and parameters that can be configured for the current cluster, see [Modifying CCE Cluster Configurations](https://support.huaweicloud.com/en-us/usermanual-cce/cce_10_0213.html). For details about the components and parameters that can be configured for the current node pool, see [Modifying Node Pool Configurations](https://support.huaweicloud.com/en-us/usermanual-cce/cce_10_0652.html).](tag:hws) 
    [For details about the components and parameters that can be configured for the current cluster, see [Modifying CCE Cluster Configurations](https://support.huaweicloud.com/intl/en-us/usermanual-cce/cce_10_0213.html). For details about the components and parameters that can be configured for the current node pool, see [Modifying Node Pool Configurations](https://support.huaweicloud.com/intl/en-us/usermanual-cce/cce_10_0652.html).](tag:hws_hk) 
    **Constraints**: 
    If you specify a component or parameter that is not supported, the configuration item will be ignored. 
    **Options**: 
    N/A 
    **Default value**: 
    N/A
  status
    object    **Definition**
    Status of **Configuration**
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apiVersion": "v3",
  "kind": "Configuration",
  "metadata": {
    "labels": {
      "nodepool_id": "61de338d-a1f9-11ed-8891-0255ac100036"
    },
    "name": "configuration"
  },
  "spec": {
    "packages": [
      {
        "configurations": [
          {
            "name": "event-rate-limit-qps",
            "value": 200
          },
          {
            "name": "support-overload",
            "value": false
          }
        ],
        "name": "kube-apiserver"
      },
      {
        "configurations": [
          {
            "name": "kube-api-qps",
            "value": 100
          },
          {
            "name": "default-scheduler",
            "value": "kube-scheduler"
          }
        ],
        "name": "kube-scheduler"
      }
    ]
  },
  "status": {}
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
