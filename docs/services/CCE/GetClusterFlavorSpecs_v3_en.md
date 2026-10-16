# GetClusterFlavorSpecs

This API is used to obtain the available cluster flavors. 
> The URL for cluster management is in the format of **https://Endpoint/uri**, where **uri** specifies the resource path for API access.

- Service: CCE (CCE)
- API Version: v3
- Request: `GET /api/v2/flavor/specifications`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --clusterType
    required    string    query    **Definition** 
    Used to obtain available flavors by cluster architecture. 
    **Range** 
    - **VirtualMachine**: CCE cluster 
    - **ARM64**: Kunpeng cluster
```

## Examples

```bash
hcloud CCE GetClusterFlavorSpecs/v3 --cli-profile=profileName --clusterType=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  clusterFlavorSpecs.[N].name
    string    **Definition** 
    Flavor name 
    **Range** 
    - **cce.s1.small**: a small-scale CCE cluster with one control plane node and a maximum of 50 worker nodes 
    - **cce.s1.medium**: a medium-scale CCE cluster with one control plane node and a maximum of 200 worker nodes 
    - **cce.s2.small**: a small-scale CCE cluster with three control plane nodes and a maximum of 50 worker nodes 
    - **cce.s2.medium**: a medium-scale CCE cluster with three control plane nodes and a maximum of 200 worker nodes 
    - **cce.s2.large**: a large-scale CCE cluster with three control plane nodes and a maximum of 1,000 worker nodes 
    - **cce.s2.xlarge**: an ultra-large-scale CCE cluster with three control plane nodes and a maximum of 2,000 worker nodes 
    [- **cce.s3.small**: a small-scale CCE cluster with five control plane nodes and a maximum of 50 worker nodes](tag:hcs,hcs_sm) 
    [- **cce.s3.medium**: a medium-scale CCE cluster with five control plane nodes and a maximum of 200 worker nodes](tag:hcs,hcs_sm) 
    [- **cce.s3.large**: a large-scale CCE cluster with five control plane nodes and a maximum of 1,000 worker nodes](tag:hcs,hcs_sm) 
    [- **cce.s3.xlarge**: an ultra-large-scale CCE cluster with five control plane nodes and a maximum of 2,000 worker nodes](tag:hcs,hcs_sm) 
    
    [Special cluster flavors in DeC are as follows:](tag:hws,hws_hk,hcs,hcs_sm) 
    [- **cce.dec.s1.small**: a small-scale DeC CCE cluster with one control plane node and a maximum of 50 worker nodes)](tag:hws,hws_hk) 
    [- **cce.dec.s1.medium**: a medium-scale DeC CCE cluster with one control plane node and a maximum of 200 worker nodes)](tag:hws,hws_hk) 
    [- **cce.dec.s1.large**: a large-scale DeC CCE cluster with one control plane node and a maximum of 1,000 worker nodes)](tag:hws,hws_hk) 
    [- **cce.dec.s1.xlarge**: an ultra-large-scale DeC CCE cluster with one control plane node and a maximum of 2,000 worker nodes)](tag:hws,hws_hk) 
    [- **cce.dec.s2.small**: a small-scale DeC CCE cluster with three control plane nodes and a maximum of 50 worker nodes)](tag:hws,hws_hk) 
    [- **cce.dec.s2.medium**: a medium-scale DeC CCE cluster with three control plane nodes and a maximum of 200 worker nodes)](tag:hws,hws_hk) 
    [- **cce.dec.s2.large**: a large-scale DeC CCE cluster with three control plane nodes and a maximum of 1,000 worker nodes)](tag:hws,hws_hk) 
    [- **cce.dec.s2.xlarge**: an ultra-large-scale DeC CCE cluster with three control plane nodes and a maximum of 2,000 worker nodes)](tag:hws,hws_hk) 
    [- **cce.dec.s3.small**: a small-scale DeC CCE cluster with five control plane nodes and a maximum of 50 worker nodes)](tag:hcs,hcs_sm) 
    [- **cce.dec.s3.medium**: a medium-scale DeC CCE cluster with five control plane nodes and a maximum of 200 worker nodes)](tag:hcs,hcs_sm) 
    [- **cce.dec.s3.large**: a large-scale DeC CCE cluster with five control plane nodes and a maximum of 1,000 worker nodes)](tag:hcs,hcs_sm) 
    [- **cce.dec.s3.xlarge**: an ultra-large-scale DeC CCE cluster with five control plane nodes and a maximum of 2,000 worker nodes)](tag:hcs,hcs_sm)
  clusterFlavorSpecs.[N].nodeCapacity
    integer    **Definition** 
    The number of nodes in a cluster 
    **Range** 
    - **50**: A maximum of 50 nodes is supported. 
    - **200**: A maximum of 200 nodes is supported. 
    - **1000**: A maximum of 1,000 nodes is supported. 
    - **2000**: A maximum of 2,000 nodes is supported.
  clusterFlavorSpecs.[N].availableMasterFlavors.[N].name
    string    **Definition** 
    Control plane node flavors 
    **Range** 
    N/A
  clusterFlavorSpecs.[N].availableMasterFlavors.[N].azs.[N]
    array<string>    **Definition** 
    AZs supported by control plane nodes
  clusterFlavorSpecs.[N].availableMasterFlavors.[N].azFaultDomains.{*}.[N]
    array<string>    **Definition** 
    Fault domains supported by the AZs where control plane nodes reside
  clusterFlavorSpecs.[N].isSoldOut
    boolean    **Definition**
    Whether the cluster flavors are sold out 
    **Range** 
    N/A
  clusterFlavorSpecs.[N].isSupportMultiAZ
    boolean    **Definition** 
    Whether the control plane nodes in a cluster can be deployed in different AZs 
    **Range** 
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "clusterFlavorSpecs": [
    {
      "availableMasterFlavors": [
        {
          "azFaultDomains": {
            "az1": [
              "FD1",
              "FD2"
            ]
          },
          "azs": [
            "az1",
            "az2"
          ],
          "name": "ac6.4xlarge.2"
        }
      ],
      "name": "cce.s2.large",
      "nodeCapacity": 1000
    },
    {
      "isSoldOut": true,
      "isSupportMultiAZ": true,
      "name": "cce.s2.xlarge",
      "nodeCapacity": 2000
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
