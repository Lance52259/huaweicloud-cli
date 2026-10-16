# ListPartitions

This API is used to obtain the partition list.

- Service: CCE (CCE)
- API Version: v3
- Request: `GET /api/v3/projects/{{project_id}}/clusters/{{cluster_id}}/partitions`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud CCE ListPartitions/v3 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
