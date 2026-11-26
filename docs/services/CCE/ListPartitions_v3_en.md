# ListPartitions

This API is used to obtain the partition list.

- Service: CCE (CCE)
- API Version: v3
- Request: `GET /api/v3/projects/{{project_id}}/clusters/{{cluster_id}}/partitions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID. For details about how to obtain the value, see [How to Obtain Parameters in the API URI](cce_02_0271.xml).
```

## Examples

```bash
hcloud CCE ListPartitions/v3 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  kind
    string    **Definition** 
    API type
    **Constraints**
    The value is fixed and cannot be changed. 
    **Range** 
    N/A 
    **Default Value** 
    List
  apiVersion
    string    **Definition** 
    API version 
    **Constraints**
    The value cannot be changed. 
    **Range**
    N/A
    **Default Value** 
    v3
  items.[N].kind
    string    **Definition** 
    API type 
    **Constraints** 
    The value cannot be changed. 
    **Range** 
    N/A 
    **Default Value** 
    Partition
  items.[N].apiVersion
    string    **Definition** 
    API version 
    **Constraints**
    The value cannot be changed. 
    **Range**
    N/A
    **Default Value** 
    v3
  items.[N].metadata.name
    string    **Definition** 
    Partition name 
    **Constraints**
    N/A 
    **Range** 
    N/A 
    **Default Value**
    N/A
  items.[N].metadata.creationTimestamp
    string    **Definition** 
    Creation time 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  items.[N].spec.hostNetwork.subnetID
    string    **Definition** 
    Subnet ID
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  items.[N].spec.containerNetwork.[N].subnetID
    string    **Definition** 
    Subnet ID
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  items.[N].spec.publicBorderGroup
    string    **Definition** 
    Group. In the CloudPond scenario, the value is the AZ ID. In the central region, the value is **center**. 
    **Constraints** 
    N/A 
    **Range** 
    N/A
    **Default Value** 
    N/A
  items.[N].spec.category
    string    **Definition**
    AZ type.
    **Constraints** 
    N/A 
    **Range** 
    - **Default**: central AZ 
    - **IES**: dedicated cloud AZ 
    - **HomeZone**: intelligent edge cloud AZ
    
     **Default Value** 
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apiVersion": "v3",
  "items": [
    {
      "apiVersion": "v3",
      "kind": "Partition",
      "metadata": {
        "creationTimestamp": "2000-1-1 00:00:35.451967 +0000 UTC",
        "name": "partitionName"
      },
      "spec": {
        "category": "Default",
        "containerNetwork": [
          {
            "subnetID": "subnetID"
          }
        ],
        "hostNetwork": {
          "subnetID": "subnetID"
        },
        "publicBorderGroup": "publicBorderGroup"
      }
    }
  ],
  "kind": "List"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
