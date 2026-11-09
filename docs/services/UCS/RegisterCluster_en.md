# RegisterCluster

This API is used to register a cluster. Third-party clusters and CCE clusters can be registered.

- Service: UCS (UCS)
- API Version: v1
- Request: `POST /v1/clusters`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --apiVersion
    required    string    body    API version. The current version is **v1**.
  --kind
    required    string    body    Resource type. For a registered cluster, set this parameter to **Cluster**.
  --metadata.name
    required    string    body    CCE cluster name or a custom cluster name (for other types of clusters).
  --spec.category
    required    string    body    Cluster type. The value must meet the requirements for **provider** and **type**. For details, see [Cluster Categories and Types](ucs_api_0024.xml).
  --spec.city
    required    string    body    City code. For details, see [City Codes](ucs_api_0023.xml). Only cities in China are supported. If it is a foreign city, you do not need to set this parameter.
  --spec.country
    required    string    body    Country code. For details, see [Country Codes](ucs_api_0022.xml).
  --spec.manageType
    required    string    body    Cluster type.
    
    - **grouped**: clusters added to a fleet
    - **discrete**: clusters not in any fleet
  --spec.provider
    required    string    body    Provider. The value must the requirements for **category** and **type**. For details, see [Cluster Categories and Types](ucs_api_0024.xml).
  --spec.type
    required    string    body    Cluster type. The value must meet the requirements for **provider** and **category**. For details, see [Cluster Categories and Types](ucs_api_0024.xml).
  --metadata.annotations.{*}
    optional    string    body    Cluster annotations information.
    
    The **kubeconfig** field is mandatory for an attached cluster, and its value is the content of the kubeconfig file. For details about how to obtain the kubeconfig file, see [Obtaining the kubeconfig File](https://support.huaweicloud.com/intl/en-us/usermanual-ucs/ucs_01_0138.html).
  --metadata.labels.{*}
    optional    string    body    Label information. This parameter can be left empty. If it is not left empty, the value must comply with the Kubernetes label specifications. A maximum of 100 labels can be added.
  --metadata.uid
    optional    string    body    Cluster ID information, which is only required when importing a CCE cluster during registration. This field is not needed for other types of clusters.
  --spec.clusterGroupID
    optional    string    body    Container fleet ID
  --spec.projectID
    optional    string    body    Project ID. This parameter is only used when a cluster is imported to CCE for registration. You can obtain the value from the **projectID** field in the [API for querying CCE clusters that have not been registered with UCS](ListManagedClusters.xml).
  --spec.region
    optional    string    body    Region information. This parameter is only used when a cluster is imported to CCE for registration. You can obtain the value from the **region** field in the [API for querying CCE clusters that have not been registered with UCS](ListManagedClusters.xml).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud UCS RegisterCluster --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud UCS RegisterCluster --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "apiVersion": "string",
    "kind": "string",
    "metadata": {
      "annotations": {
        "{*}": "value"
      },
      "labels": {
        "{*}": "value"
      },
      "name": "string",
      "uid": "string"
    },
    "spec": {
      "category": "string",
      "city": "string",
      "clusterGroupID": "string",
      "country": "string",
      "manageType": "string",
      "projectID": "string",
      "provider": "string",
      "region": "string",
      "type": "string"
    }
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud UCS RegisterCluster --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  uid
    string    Cluster ID
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "uid": "b0d1ecb5-7947-11ee-9467-0255ac1001bf"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
