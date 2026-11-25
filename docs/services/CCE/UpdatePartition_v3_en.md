# UpdatePartition

This API is used to update a partition.

- Service: CCE (CCE)
- API Version: v3
- Request: `PUT /api/v3/projects/{{project_id}}/clusters/{{cluster_id}}/partitions/{{partition_name}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID. For details about how to obtain the value, see [How to Obtain Parameters in the API URI](cce_02_0271.xml).
  --partition_name
    required    string    path    **Definition** 
    Partition name
    **Constraints** 
    N/A 
    **Range**
    N/A 
    **Default Value** 
    N/A
  --apiVersion
    optional    string    body    **Definition** 
    API version 
    **Constraints**
    The value cannot be changed. 
    **Range**
    N/A
    **Default Value** 
    v3
  --kind
    optional    string    body    **Definition** 
    API type 
    **Constraints** 
    The value is fixed and cannot be changed. 
    **Range** 
    N/A 
    **Default Value** 
    Partition
  --metadata.name
    optional    string    body    **Definition** 
    Partition name
    **Constraints** 
    N/A 
    **Range**
    N/A 
    **Default Value** 
    N/A
  --spec.category
    optional    string    body    **Definition** 
    AZ type. 
    **Constraints** 
    N/A 
    **Range** 
    - **Default**: central AZ 
    - **IES**: dedicated cloud AZ 
    - **HomeZone**: intelligent edge cloud AZ 
    
    **Default Value** 
    N/A
  --spec.containerNetwork.[N].subnetID
    optional    string    body    **Definition** 
    Subnet ID. To obtain the value:
    - Method 1: Log in to the VPC console and click the target subnet on the **Subnets** page. You can view the IPv4 subnet ID on the displayed page. 
    - Method 2: Use the VPC APIs. 
    [For details, see [Querying Subnets](https://support.huaweicloud.com/en-us/api-vpc/vpc_subnet01_0003.html).](tag:hws) 
    [For details, see [Querying Subnets](https://support.huaweicloud.com/intl/en-us/api-vpc/vpc_subnet01_0003.html).](tag:hws_hk) 
    
    **Constraints**
    N/A 
    **Range** 
    N/A
    **Default Value**
    N/A
  --spec.hostNetwork.subnetID
    optional    string    body    **Definition** 
    Subnet ID. To obtain the value: 
    - Method 1: Log in to the VPC console and click the target subnet on the **Subnets** page. You can view the IPv4 subnet ID on the displayed page. 
    - Method 2: Use the VPC APIs. 
    [For details, see [Querying Subnets](https://support.huaweicloud.com/en-us/api-vpc/vpc_subnet01_0003.html).](tag:hws)
    [For details, see [Querying Subnets](https://support.huaweicloud.com/intl/en-us/api-vpc/vpc_subnet01_0003.html).](tag:hws_hk) 
    
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --spec.publicBorderGroup
    optional    string    body    **Definition** 
    Group. In the CloudPond scenario, the value is the AZ ID. In the central region, the value is **center**.
    **Constraints** 
    N/A
    **Range**
    N/A
    **Default Value** 
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CCE UpdatePartition/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CCE UpdatePartition/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "apiVersion": "v3",
    "kind": "Partition",
    "metadata": {
      "name": "partitionName"
    },
    "spec": {
      "category": "category",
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
  },
  "path": {
    "cluster_id": "value",
    "partition_name": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CCE UpdatePartition/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  kind
    string    **Definition** 
    API type 
    **Constraints** 
    The value cannot be changed. 
    **Range** 
    N/A 
    **Default Value** 
    Partition
  apiVersion
    string    **Definition** 
    API version 
    **Constraints**
    The value cannot be changed. 
    **Range**
    N/A
    **Default Value** 
    v3
  metadata.name
    string    **Definition** 
    Partition name 
    **Constraints**
    N/A 
    **Range** 
    N/A 
    **Default Value**
    N/A
  metadata.creationTimestamp
    string    **Definition** 
    Creation time 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  spec.hostNetwork.subnetID
    string    **Definition** 
    Subnet ID
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  spec.containerNetwork.[N].subnetID
    string    **Definition** 
    Subnet ID
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  spec.publicBorderGroup
    string    **Definition** 
    Group. In the CloudPond scenario, the value is the AZ ID. In the central region, the value is **center**. 
    **Constraints** 
    N/A 
    **Range** 
    N/A
    **Default Value** 
    N/A
  spec.category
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
    "publicBorderGroup": "center"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
