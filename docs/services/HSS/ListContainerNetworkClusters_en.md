# ListContainerNetworkClusters

This API is used to query clusters protected by container security.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/container-network/cluster`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    required    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    Mandatory.
    **Range**
    Value range: 10 to 200
    **Default Value**
    10
  --offset
    required    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    N/A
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
hcloud HSS ListContainerNetworkClusters --cli-profile=profileName --project_id=value --limit=1 --offset=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Total
  data_list.[N].cluster_id
    string    Specifies the cluster ID.
  data_list.[N].cluster_name
    string    Cluster name
  data_list.[N].cluster_type
    string    Cluster type. It can be:
      - cce: CCE cluster
      - k8s: Kubernetes cluster
      - ali: Alibaba Cloud cluster
      - tencent: Tencent Cloud cluster
      - azure: Microsoft Azure Cloud cluster
      - aws: AWS Cloud cluster
      - self_built_hw: Huawei Cloud self-built cluster
      - self_built_idc: IDC on-premises cluster
  data_list.[N].version
    string    Version
  data_list.[N].mode
    string    Network model. The options are as follows:
      - overlay_l2: container tunnel network
      - vpc-router: VPC network
      - eni: cloud-native network 2.0
      - native-network: native Kubernetes network
  data_list.[N].namespace_num
    integer    Number of namespaces
  data_list.[N].policy_num
    integer    Number of policies
  data_list.[N].protection_status
    boolean    **Definition**
    Protection status.
    **Range**
    - **true**: protected
    - **false**: not protected
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "cluster_id": "b075094b-d21a-499a-9006-624089c94402",
      "cluster_name": "ywk-55555",
      "cluster_type": "self_built_hw",
      "mode": "native-network",
      "namespace_num": 0,
      "policy_num": 0,
      "protection_status": true
    },
    {
      "cluster_id": "3af2ba4f-1c1d-11ef-935c-0255ac100b0f",
      "cluster_name": "cce-hss-jwmtest",
      "cluster_type": "cce",
      "mode": "eni",
      "namespace_num": 0,
      "policy_num": 0,
      "protection_status": true,
      "version": "v1.29"
    }
  ],
  "total_num": 13
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
