# UpdateAgentDaemonset

This API is used to update a cluster daemonset.

- Service: HSS (HSS)
- API Version: v5
- Request: `PUT /v5/{{project_id}}/container/kubernetes/clusters/{{cluster_id}}/daemonsets`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --region
    optional    string    header    **Definition**
    Region ID, which is used to query assets in the required region. For details about how to obtain a region ID, see [Obtaining a Region ID](hss_02_0026.xml).
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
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
  --agent_version
    optional    string    body    Agent version
  --auto_upgrade
    optional    boolean    body    Enable automatic agent upgrade.
  --cce_protection_type
    optional    string    body    CCE protection type, which is used in the CCE integration protection scenario. The value can be**:
      - **cluster_level**: cluster-level protection
      - **node_level**: node-level protection
  --charging_mode
    optional    string    body    Billing mode, which is used in the scenario where CCE integrated protection is called. The value can be**:
      - **on_demand**: pay-per-use
      - **free_security_check**: free of charge
  --cluster_name
    optional    string    body    Cluster name
  --invoked_service
    optional    string    body    Calling service. The default value is **hss**, which is used in the CCE integration protection calling scenario. The options are as follows**:
      - **hss
      - **cce
  --prefer_packet_cycle
    optional    boolean    body    The yearly/monthly quota is preferentially used. This parameter is used in the CCE integrated protection scenario. The default value is **false**.
  --resource_info.cpu_limit
    optional    string    body    **Definition**
    Maximum number of CPUs
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 32 characters.
    **Default Value**
    N/A
  --resource_info.mem_limit
    optional    string    body    **Definition**
    Maximum memory size
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 32 characters.
    **Default Value**
    N/A
  --resource_info.mode
    optional    string    body    **Definition**
    Resource limit type: **default**,** customized**, or **adaptive**
    **Constraints**
    N/A
    **Range**
    - **default**: default type
    - **customized**: user-defined type
    - **adaptive**: adaptive type
    
    **Default Value**
    N/A
  --runtime_info.[N].runtime_name
    optional    string    body    Runtime name. Its value can be:
      - crio_endpoint: CRIO
      - containerd_endpoint: Containerd
      - docker_endpoint: Docker
      - isulad_endpoint: Isulad
      - podman_endpoint: Podman
  --runtime_info.[N].runtime_path
    optional    string    body    Runtime path
  --schedule_info.node_selector.[N]
    optional    array<string>    body    Node selector
  --schedule_info.pod_tolerances.[N]
    optional    array<string>    body    Pod tolerance
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS UpdateAgentDaemonset --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS UpdateAgentDaemonset --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "agent_version": "3.2.10",
    "auto_upgrade": true,
    "cce_protection_type": "default",
    "charging_mode": "default",
    "cluster_name": "my_cluster_name",
    "invoked_service": "hss",
    "prefer_packet_cycle": false,
    "resource_info": {
      "cpu_limit": "0.2",
      "mem_limit": "800",
      "mode": "default"
    },
    "runtime_info": [
      {
        "runtime_name": "podman_endpoint",
        "runtime_path": "unix:///var/run/isulad.sock"
      }
    ],
    "schedule_info": {
      "node_selector": [
        {}
      ],
      "pod_tolerances": [
        {}
      ]
    }
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS UpdateAgentDaemonset --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
