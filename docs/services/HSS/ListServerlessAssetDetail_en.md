# ListServerlessAssetDetail

This API is used to query details about a serverless asset. (This API has been deprecated.)

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/serverless/asset/detail`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --asset_id
    required    string    query    **Definition**
    Asset ID. The dimension is determined based on the **category** parameter. For example, if **category** is set to **container**, **asset_id** is the container ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 255 characters.
    **Default Value**
    N/A
  --category
    required    string    query    **Definition**
    Asset dimension.
    **Constraints**
    N/A
    **Range**
    - **container**: container dimension
    **Default Value**
    container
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
hcloud HSS ListServerlessAssetDetail --cli-profile=profileName --project_id=value --asset_id=value --category=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  container_id
    string    **Definition**
    Container ID
    **Range**
    The value can contain 0 to 255 characters.
  container_name
    string    **Definition**
    Container name.
    **Range**
    The value can contain 0 to 255 characters.
  container_status
    string    **Definition**
    Container status
    **Range**
    - **Running**: running
    - **Terminated**
    - **Waiting**
  workload_id
    string    **Definition**
    Workload ID.
    **Range**
    The value can contain 0 to 255 characters.
  workload_name
    string    **Definition**
    Workload Name
    **Range**
    The value can contain 0 to 255 characters.
  workload_type
    string    **Definition**
    Workload Type
    **Range**
    The value can contain 0 to 255 characters.
  cluster_id
    string    **Definition**
    Cluster ID.
    **Range**
    The value can contain 0 to 64 characters.
  cluster_name
    string    **Definition**
    Cluster.
    **Range**
    The value can contain 0 to 64 characters.
  namespace
    string    **Definition**
    Namespace.
    **Range**
    The value can contain 0 to 64 characters.
  pod_id
    string    **Definition**
    pod id
    **Range**
    The value can contain 0 to 64 characters.
  pod_name
    string    **Definition**
    Instance
    **Range**
    The value can contain 0 to 255 characters.
  pod_ip
    string    **Definition**
    Instance IP address.
    **Range**
    The value can contain 0 to 255 characters.
  image_id
    string    **Definition**
    Image ID.
    **Range**
    The value can contain 0 to 255 characters.
  image_name
    string    **Definition**
    Image name.
    **Range**
    The value can contain 0 to 255 characters.
  create_time
    integer    **Definition**
    Creation time.
    **Range**
    The value range is 0 to 4,071,095,999,000.
  labels
    string    **Definition**
    Tag list
    **Range**
    The value can contain 0 to 255 characters.
  cpu_limit
    string    **Definition**
    CPU limit.
    **Range**
    The value can contain 0 to 64 characters.
  memory_limit
    string    **Definition**
    Memory Limit
    **Range**
    The value can contain 0 to 64 characters.
  command
    string    **Definition**
    Startup command
    **Range**
    The value can contain 0 to 65,535 characters.
  args
    string    **Definition**
    Startup command arguments.
    **Range**
    The value can contain 0 to 65,535 characters.
  working_dir
    string    **Definition**
    Working Directory
    **Range**
    The value can contain 0 to 65,535 characters.
  port_info.[N].container_port
    integer    Container port
  port_info.[N].host_ip
    string    Host IP address.
  port_info.[N].host_port
    integer    Host port
  port_info.[N].port_name
    string    Port
  port_info.[N].protocol
    string    Port protocol. The following is an example:
    - **TCP**. The default value is TCP.
    - **UDP**
  mount_list.[N].host_path
    string    Host Path
  mount_list.[N].mount_path
    string    Mount path.
  mount_list.[N].mount_propagation
    string    Mount propagation mode
  mount_list.[N].read_only
    boolean    Read-only
  mount_list.[N].mount_name
    string    Volume name,
  mount_list.[N].sub_path
    string    Sub-path
  mount_list.[N].sub_path_expr
    string    Subpath expression
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "args": "hss-test 30",
  "cluster_id": "23e024c5-0bd0-11f0-ab99-0255ac1001b3",
  "cluster_name": "hss-test-cluster",
  "command": "/pause",
  "container_id": "7b64a80a9b78cd0a2bab2c6ae79969faf028130f08bcab676bb06b850a6ed222",
  "container_name": "hss-test",
  "container_status": "Running",
  "cpu_limit": "500m",
  "create_time": 1761535684279,
  "image_id": "ee767c0a1695c44d159a2d144eece4511bb303c23fcacf324dcdbd33b117fa6d",
  "image_name": "hss-tomcat",
  "labels": "string",
  "memory_limit": "512M",
  "mount_list": [
    {
      "host_path": "/opt/test/hss",
      "mount_name": "hss_volume",
      "mount_path": "/opt/test/hss",
      "mount_propagation": "shared",
      "read_only": false,
      "sub_path": "/etc/nginx/nginx.conf",
      "sub_path_expr": "$(POD_NAME)/$(CONTAINER_NAME)"
    }
  ],
  "namespace": "aaa",
  "pod_id": "f94a8937-0380-47b8-9425-24bce282941d",
  "pod_ip": "192.168.1.1",
  "pod_name": "image-sync-job-test",
  "port_info": [
    {
      "container_port": 22,
      "host_ip": "192.168.1.2",
      "host_port": 8088,
      "port_name": "Port name.",
      "protocol": "TCP"
    }
  ],
  "working_dir": "/opt/hss/agent",
  "workload_id": "6578swaqcd0a2basw82938swq8130f08bcabssw1qzwew",
  "workload_name": "hss-test",
  "workload_type": "deployment"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
