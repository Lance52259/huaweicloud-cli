# ListClusterProtectionInfo

This API is used to query cluster protection information.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/cluster-protect/clusters`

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
hcloud HSS ListClusterProtectionInfo --cli-profile=profileName --project_id=value --limit=1 --offset=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number.
    **Range**
    Minimum value: 0; maximum value: 10,000
  data_list.[N].cluster_name
    string    **Definition**
    Cluster name.
    **Range**
    N/A
  data_list.[N].cluster_id
    string    **Definition**
    Cluster ID.
    **Range**
    N/A
  data_list.[N].cluster_version
    string    **Definition**
    Cluster version.
    **Range**
    N/A
  data_list.[N].protect_status
    string    **Definition**
    Whitelist rule type.
    **Range**
    - **unprotected**: not protected
    - **plugin error**
    - **protected with policy**: protected by a policy
    - **deploy policy failed**: Policy deployment failed.
    - protected without policy: not protected by any policies
    - **uninstall failed**: Uninstallation failed.
    - **uninstall**
  data_list.[N].policy_num
    integer    **Definition**
    Number of policies.
    **Range**
    N/A
  data_list.[N].cluster_status
    string    **Definition**
    Cluster status.
    **Range**
    - **Available**
    - **Unavailable**
  data_list.[N].cluster_type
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
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "cluster_id": "05677f29-1ab0-4ea0-91a3-a72cb8bae59c",
      "cluster_name": "dfx-master",
      "cluster_status": "Available",
      "cluster_type": "self_built_idc",
      "policy_num": 0,
      "protect_status": "unprotected"
    }
  ],
  "total_num": 14
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
