# ShowK8sPodDetail

This API is used to query pod details.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/kubernetes/{{pod_name}}/pod/detail`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --pod_name
    required    string    path    Pod name
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID, which is used to filter assets in different enterprise projects. For details, see [Obtaining an Enterprise Project ID](hss_02_0027.xml).
    To query assets in all enterprise projects, set this parameter to **all_granted_eps**.
    **Constraints**
    You need to set this parameter only after the enterprise project function is enabled.
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    **0**: default enterprise project.
```

## Examples

```bash
hcloud HSS ShowK8sPodDetail --cli-profile=profileName --project_id=value --pod_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  pod_name
    string    Pod name
  namespace_name
    string    Name
  cluster_name
    string    Cluster.
  node_name
    string    Node name
  label
    string    Label
  cpu
    string    Used CPU
  memory
    string    Memory usage
  cpu_limit
    string    CPU limit
  memory_limit
    string    Memory Limit
  node_ip
    string    Node IP address
  pod_ip
    string    Pod IP
  status
    string    Pod status. It can be:
    - **Pending**: The pod has been accepted by the Kubernetes system, but no container images have been created.
    - **Running**: The pod has been bound to a node, and all containers have been created.
    - **Succeeded**: All containers in the pod have been terminated and will not be restarted.
    - **Failed**: All containers in the pod have been terminated, and at least one container was terminated due to a fault.
    - **Unknown**: The pod status cannot be obtained, usually because of an error during the communication with the pod server.
  create_time
    integer    Created At
  containers.[N].id
    string    **Definition**
    ID
    **Range**
    The value can contain 0 to 255 characters.
  containers.[N].region_id
    string    **Definition**
    Region.
    **Range**
    The value can contain 0 to 255 characters.
  containers.[N].container_id
    string    **Definition**
    Container ID.
    **Range**
    The value can contain 0 to 255 characters.
  containers.[N].container_name
    string    **Definition**
    Container name.
    **Range**
    The value can contain 0 to 255 characters.
  containers.[N].image_name
    string    **Definition**
    Image name.
    **Range**
    The value can contain 0 to 255 characters.
  containers.[N].status
    string    **Definition**
    Container status.
    **Range**
    - **Running**
    - **Terminated**
    - **Waiting**
  containers.[N].create_time
    integer    **Definition**
    Creation time.
    **Range**
    The value range is 0 to 4,071,095,999,000.
  containers.[N].cpu_limit
    string    **Definition**
    CPU limit.
    **Range**
    The value can contain 0 to 64 characters.
  containers.[N].memory_limit
    string    **Definition**
    Memory limit.
    **Range**
    The value can contain 0 to 64 characters.
  containers.[N].restart_count
    integer    **Definition**
    Number of restarts.
    **Range**
    The value range is 0 to 20.
  containers.[N].pod_name
    string    **Definition**
    Pod name.
    **Range**
    The value can contain 0 to 64 characters.
  containers.[N].cluster_name
    string    **Definition**
    Cluster.
    **Range**
    The value can contain 0 to 64 characters.
  containers.[N].cluster_id
    string    **Definition**
    Cluster ID.
    **Range**
    The value can contain 0 to 64 characters.
  containers.[N].cluster_type
    string    **Definition**
    Cluster type.
    **Range**
    - **k8s**: native Kubernetes cluster
    - **cce**: CCE cluster
    - **ali**: Alibaba Cloud cluster
    - **tencent**: Tencent Cloud cluster
    - **azure**: Microsoft Azure Cloud cluster
    - **aws**: AWS Cloud cluster
    - **self_built_hw**: customer-built cluster on Huawei Cloud
    - **self_built_idc**: IDC on-premises cluster
  containers.[N].risky
    boolean    **Definition**
    Risky or not.
    **Range**
    **true** (risky) or **false** (safe)
  containers.[N].low_risk
    integer    **Definition**
    Number of low risks.
    **Range**
    The value range is 0 to 2,147,483,647.
  containers.[N].medium_risk
    integer    **Definition**
    Number of medium risks.
    **Range**
    The value range is 0 to 2,147,483,647.
  containers.[N].high_risk
    integer    **Definition**
    Number of high risks.
    **Range**
    The value range is 0 to 2,147,483,647.
  containers.[N].fatal_risk
    integer    **Definition**
    Number of critical risks.
    **Range**
    The value range is 0 to 2,147,483,647.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cluster_name": "glz-2451",
  "containers": [
    {
      "cluster_id": "a03efb0c-xxxx-xxxx-xxxx-0255ac100b0b",
      "cluster_name": "glz-2451",
      "cluster_type": "cce",
      "container_id": "b9e0fc15f74ccff251736c3e091f57b239b4d1ee25da615e1000e59aef54c98f",
      "container_name": "webhook",
      "cpu_limit": "2",
      "create_time": 1720916341000,
      "fatal_risk": 0,
      "high_risk": 0,
      "id": "66a9f98c-xxxx-xxxx-xxxx-37f99fbed435",
      "image_name": "hwofficial/local-dns-admission-controller:1.6.8",
      "low_risk": 0,
      "medium_risk": 0,
      "memory_limit": "2Gi",
      "pod_name": "node-local-dns-admission-controller-678d87b4cc-78qqt",
      "region_id": "cn-north-7",
      "restart_count": 0,
      "risky": true,
      "status": "Running"
    }
  ],
  "cpu": "1",
  "cpu_limit": "2",
  "create_time": 1720916013000,
  "label": "{\"release\":\"cceaddon-node-local-dns\",\"pod-template-hash\":\"678d87b4cc\",\"k8s-app\":\"node-local-dns-admission-controller\"}",
  "memory": "1Gi",
  "memory_limit": "2Gi",
  "namespace_name": "kube-system",
  "node_ip": "192.168.1.18",
  "node_name": "192.168.1.18",
  "pod_ip": "192.168.1.166",
  "pod_name": "node-local-dns-admission-controller-678d87b4cc-78qqt",
  "status": "Running"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
