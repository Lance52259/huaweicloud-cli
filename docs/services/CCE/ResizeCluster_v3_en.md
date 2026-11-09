# ResizeCluster

This API is used to modify the specifications of a cluster. 

> - The URL for cluster management is in the format of **https://Endpoint/uri**, in which *uri* indicates the resource path, that is, the path for API access. 
> [- For details about constraints, see [Changing Cluster Scale] (https://support.huaweicloud.com/en-us/usermanual-cce/cce_10_0403.html).](tag:hws) 
> [- For details about constraints, see [Changing Cluster Scale](https://support.huaweicloud.com/intl/en-us/usermanual-cce/cce_10_0403.html).](tag:hws_hk)

- Service: CCE (CCE)
- API Version: v3
- Request: `POST /api/v3/projects/{{project_id}}/clusters/{{cluster_id}}/operation/resize`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID. For details about how to obtain the value, see [How to Obtain Parameters in the API URI](cce_02_0271.xml).
  --errorStatus
    optional    string    query    This field allows a cluster to be in the Error state if exceptions occur when the cluster is being deleted.
    If the value of **errorStatus** is null, the cluster stays in the **Deleting** state, not **Error**.
  --flavorResize
    required    string    body    **Definition** 
    The target flavor to be changed. You can only adjust the maximum number of worker nodes in a cluster. The number of control plane nodes is fixed and cannot be altered, and the cluster flavor cannot be downgraded. Suppose the original cluster flavor is **cce.s2.medium**. In that case, you can only upgrade it to **cce.s2.large** or higher, but you cannot downgrade it to **cce.s2.small** or **cce.s1.medium**. 
    **Constraints**
    You are advised to select this option for the cluster that has 1,000 nodes or fewer. The cluster scale is limited by the VPC route table. If you upgrade the cluster flavor to **cce.s2.xlarge**, the actual number of nodes may be less than the target number.
    **Range** 
    - **cce.s1.small**: a small-scale CCE cluster with one control plane node and a maximum of 50 worker nodes 
    - **cce.s1.medium**: a medium-scale CCE cluster with one control plane node and a maximum of 200 worker nodes 
    - **cce.s2.small**: a small-scale CCE cluster with three control plane nodes and a maximum of 50 worker nodes 
    - **cce.s2.medium**: a medium-scale CCE cluster with three control plane nodes and a maximum of 200 worker nodes 
    - **cce.s2.large**: a large-scale CCE cluster with three control plane nodes and a maximum of 1,000 worker nodes 
    - **cce.s2.xlarge**: an ultra-large-scale CCE cluster with three control plane nodes and a maximum of 2,000 worker nodes 
    - [**cce.s3.small**: a small-scale CCE cluster with five control plane nodes and a maximum of 50 worker nodes](tag:hcs,hcs_sm) 
    - [**cce.s3.medium**: a medium-scale CCE cluster with five control plane nodes and a maximum of 200 worker nodes](tag:hcs,hcs_sm) 
    - [**cce.s3.large**: a large-scale CCE cluster with five control plane nodes and a maximum of 1,000 worker nodes](tag:hcs,hcs_sm) 
    - [**cce.s3.xlarge**: an ultra-large-scale CCE cluster with five control plane nodes and a maximum of 2,000 worker nodes](tag:hcs,hcs_sm) **Default Value** N/A 
    **Default Value** 
    N/A 
    
    > The fields in the parameters are described as follows: 
    > - **s1**: specifies a cluster with one control plane node. If the control plane node is faulty, the cluster will become unavailable, but running workloads in the cluster are not affected. 
    > - **s2**: specifies an HA cluster with three control plane nodes. If one of the control plane nodes is faulty, the cluster is still available. 
    > [- **s3**: specifies an ultra-HA cluster with five control plane nodes. If two of the control plane nodes are faulty, the cluster is still available.](tag:hcs,hcs_sm) 
    > [- **dec**: specifies a Dec CCE cluster. For example, **cce.dec.s1.small** specifies a small-scale DeC CCE cluster with one control plane node and a maximum of 50 worker nodes.](tag:hws,hws_hk) 
    > - **small**: specifies that a cluster can manage a maximum of 50 worker nodes. 
    > - **medium**: specifies that a cluster can manage a maximum of 200 worker nodes. 
    > - **large**: specifies that a cluster can manage a maximum of 1,000 worker nodes. 
    > - **xlarge**: specifies that a cluster can manage a maximum of 2,000 worker nodes.
  --extendParam.decMasterFlavor
    optional    string    body    **Definition** 
    The flavors of the control plane nodes can be specified for a DeC CCE cluster. 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --extendParam.isAutoPay
    optional    string    body    **Definition** 
    Whether to enable auto payment 
    **Constraints** 
    N/A **Range** 
    - **true**: Auto payment is enabled. 
    - **false**: Auto payment is not enabled. 
    > This parameter is valid only for clusters billed on a yearly/monthly basis. If this parameter is not set, auto payment is disabled by default. 
    
    **Default Value** 
    N/A
  --skippedTasks.[N]
    optional    array<string>    body    **Definition** 
    Whether to skip some tasks during a cluster flavor change 
    **Constraints** 
    N/A 
    **Range** 
    - **IngressChecker**: The check of configuration consistency between the ingress and ELB is skipped during the cluster flavor change. 
    
    > - Skipping this consistency check may interrupt services. 
    > - If the cluster is unavailable or overloaded, this consistency check must be skipped. If it is not skipped, the cluster flavor change will fail. [Before changing the cluster flavor, ensure that the consistency problem has been resolved by referring to [What Should I Do If the LoadBalancer Ingress Configuration Is Inconsistent with the Load Balancer Configuration During a CCE Cluster Upgrade?](https://support.huaweicloud.com/en-us/cce_faq/cce_faq_00493.html).](tag:hws)[Before changing the cluster flavor, ensure that the consistency problem has been resolved by referring to [What Should I Do If the LoadBalancer Ingress Configuration Is Inconsistent with the Load Balancer Configuration During a CCE Cluster Upgrade?](https://support.huaweicloud.com/intl/en-us/cce_faq/cce_faq_00493.html)](tag:hws_hk) 
    
    **Default Value** 
    An unavailable cluster includes **IngressChecker** by default.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CCE ResizeCluster/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CCE ResizeCluster/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "extendParam": {
      "decMasterFlavor": "string",
      "isAutoPay": "string"
    },
    "flavorResize": "string",
    "skippedTasks": [
      {}
    ]
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  },
  "query": {
    "errorStatus": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CCE ResizeCluster/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  jobID
    string    **Definition** 
    Job ID 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  orderID
    string    **Definition** 
    ID of the order for modifying the flavor of a yearly/monthly cluster. 
    **Constraints** 
    APIs v2 do not allow you to change the flavor of a yearly/monthly cluster. 
    **Range**
    N/A 
    **Default Value** 
    N/A
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "jobID": "13b8d958-8fcf-11ed-aef3-0255ac1001bd"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
