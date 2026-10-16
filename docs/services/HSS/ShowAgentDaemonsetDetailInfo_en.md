# ShowAgentDaemonsetDetailInfo

This API is used to obtain cluster daemonset information.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/container/kubernetes/clusters/{{cluster_id}}/daemonsets`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID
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
hcloud HSS ShowAgentDaemonsetDetailInfo --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  yaml_content
    string    Original YAML
  node_num
    integer    Total number of nodes.
  runtime_info.[N].runtime_name
    string    Runtime name. Its value can be:
      - crio_endpoint: CRIO
      - containerd_endpoint: Containerd
      - docker_endpoint: Docker
      - isulad_endpoint: Isulad
      - podman_endpoint: Podman
  runtime_info.[N].runtime_path
    string    Runtime path
  cluster_status
    string    **Definition**
    Cluster status.
    **Constraints**
    N/A
    **Range**
    Its value can be**:
    - **Available**: The cluster is running properly.
    - **Unavailable**: The cluster is exhibiting unexpected behavior. Manually delete the cluster or contact the administrator to delete the cluster.
    - **ScalingUp**: Nodes are being added to the cluster.
    - **ScalingDown**: The cluster is being downsized to fewer nodes.
    - **Creating**: The cluster is being created.
    - **Deleting**: The cluster is being deleted.
    - **Upgrading**: The cluster is being upgraded.
    - **Resizing**: Cluster specifications are being changed.
    - **RollingBack**: The cluster is being rolled back.
    - **RollbackFailed**: The cluster fails to be rolled back. In this case, contact the administrator to perform the rollback again.
    - **Empty**: The cluster has no resources.
    
    **Default Value**
    N/A
  ds_info.desired_num
    integer    Target quantity
  ds_info.current_num
    integer    Quantity
  ds_info.ready_num
    integer    Ready quantity
  installed_status
    string    **Definition**
    Cluster DS installation status.
    **Constraints**
    N/A
    **Range**
    Its value can be**:
    - **installing**: The component is being installed.
    - **install_success**: The installation is successful.
    - **install_failed**: The installation failed.
    - **partially_success**: The installation is partially successful.
    - **upgrade_success**: The upgrade is successful.
    - **upgrade_failed**: The upgrade failed.
    - **upgrading**: The upgrade is in progress.
    - **none**: not installed
    **Default Value**
    N/A
  schedule_info.node_selector.[N]
    array<string>    Node selector
  schedule_info.pod_tolerances.[N]
    array<string>    Pod tolerance
  resource_info.mode
    string    **Definition**
    Resource limit type: **default**,** customized**, or **adaptive**
    **Range**
    - **default**: default type
    - **customized**: user-defined type
    - **adaptive**: adaptive type
  resource_info.cpu_limit
    string    **Definition**
    Maximum number of CPUs
    **Range**
    The value can contain 0 to 32 characters.
  resource_info.mem_limit
    string    **Definition**
    Maximum memory size
    **Range**
    The value can contain 0 to 32 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cluster_status": "Available",
  "installed_status": "install_success",
  "node_num": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
