# ListContainerNodes

This API is used to query the container node list.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/container/nodes`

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
    The value can contain 0 to 128 characters.
    
    **Default Value**
    N/A
  --agent_status
    optional    string    query    **Definition**
    Agent status.
    **Constraints**
    N/A
    **Range**
    The options are as follows:
    - **installed**
    - **not_installed**
    - **online**
    - **offline**
    - **install_failed**
    - **installing**
    **Default Value**
    N/A
  --container_node
    optional    boolean    query    **Definition**
    Check whether the node is a container node.
    **Constraints**
    N/A
    **Range**
    - **true**: container node
    - **false**: non-containerized node
    
    **Default Value**
    false
  --container_tags
    optional    string    query    **Definition**
    Tag used to identify a CCE node or user-built node.
    **Constraints**
    N/A
    **Range**
    The options are as follows:
     - **cce**: CCE node
    - **self**: user-built node
    - **other**: other node
    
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
  --host_name
    optional    string    query    **Definition**
    Node name.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    N/A
    **Range**
    Value range: 10 to 200
    
    **Default Value**
    10
  --offset
    optional    integer    query    **Definition**
    Start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    
    **Default Value**
    0
  --protect_status
    optional    string    query    **Definition**
    Protection status.
    **Constraints**
    N/A
    **Range**
    The options are as follows:
    - **closed**
    - **opened**
    
    **Default Value**
    N/A
  --version
    optional    string    query    **Definition**
    Check whether the node is a container node.
    **Constraints**
    N/A
    **Range**
    - **hss.version.null**: none
    - **hss.version.basic**: basic edition
    - **hss.version.advanced**: professional edition
    - **hss.version.enterprise**: enterprise edition
    - **hss.version.premium**: premium edition
    - **hss.version.wtp**: WTP edition
    - **hss.version.container.enterprise**: container edition
    
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListContainerNodes --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListContainerNodes --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "agent_status": "value",
    "container_node": true,
    "container_tags": "value",
    "enterprise_project_id": "value",
    "host_name": "value",
    "limit": 1,
    "offset": 1,
    "protect_status": "value",
    "version": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListContainerNodes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number of container nodes.
    **Range**
    Value range: 0 to 65,535
  data_list.[N].agent_id
    string    **Definition**
    Agent ID
    **Range**
    The value can contain 0 to 64 characters.
  data_list.[N].host_id
    string    **Definition**
    Server ID.
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].host_name
    string    **Definition**
    Node name.
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].host_status
    string    **Definition**
    Server status.
    **Range**
    The options are as follows:
      - **ACTIVE**: running
    - **SHUTOFF**: shut down
      - **BUILDING**: creating
      - **ERROR**: faulty
  data_list.[N].agent_status
    string    **Definition**
    Agent status.
    **Range**
    The options are as follows:
      - **not_installed**
      - **online**
      - **offline**
  data_list.[N].protect_status
    string    **Definition**
    Protection status.
    **Range**
    The options are as follows:
      - **closed**
      - **opened**
  data_list.[N].protect_interrupt
    boolean    **Definition**
    Whether protection is interrupted.
    **Range**
      - **true**: The protection is interrupted.
      - **false**: Protection is not interrupted.
  data_list.[N].protect_degradation
    boolean    **Definition**
    Whether protection is degraded.
    **Range**
      - **true**: The protection is degraded.
      - **false**: Protection is not degraded.
  data_list.[N].degradation_reason
    string    **Definition**
    Protection degradation cause.
    **Range**
    The value can contain 1 to 32 characters.
  data_list.[N].container_tags
    string    **Definition**
    Tag used to identify a CCE node or user-built node.
    **Range**
    The options are as follows:
    - **cce**: CCE node
    - **self**: user-built node
    - **other**: other node
  data_list.[N].private_ip
    string    **Definition**
    Private IP address.
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].public_ip
    string    **Definition**
    EIP.
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].resource_id
    string    **Definition**
    HSS quota ID (UUID).
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].group_name
    string    **Definition**
    Server group name.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].enterprise_project_name
    string    **Definition**
    Enterprise project name.
    **Range**
    The value can contain 0 to 256 characters.
  data_list.[N].detect_result
    string    **Definition**
    Cloud server security scan result.
    **Range**
    The options are as follows:
    - **undetected**: not checked
    - **clean**: no risks detected
    - **risk**: risks detected
    - **scanning**: scan in progress
  data_list.[N].asset
    integer    **Definition**
    Asset risks.
    **Range**
    Value range: 0 to 2,097,152
  data_list.[N].vulnerability
    integer    **Definition**
    Vulnerability risks.
    **Range**
    Value range: 0 to 2,097,152
  data_list.[N].intrusion
    integer    **Definition**
    Intrusion risks.
    **Range**
    Value range: 0 to 2,097,152
  data_list.[N].policy_group_id
    string    **Definition**
    Policy group ID.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].policy_group_name
    string    **Definition**
    Policy group name.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].is_container_node
    boolean    **Definition**
    Whether it is a container node.
    **Range**
    - **true**: container node
    - **false**: non-containerized node
  data_list.[N].version
    string    **Definition**
    Protection edition enabled on the node.
    **Range**
    - **hss.version.null**: none
    - **hss.version.basic**: basic edition
    - **hss.version.advanced**: professional edition
    - **hss.version.enterprise**: enterprise edition
    - **hss.version.premium**: premium edition
    - **hss.version.wtp**: WTP edition
    - **hss.version.container.enterprise**: container edition
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "agent_id": "2d0fe7824005bf001220ad9d892e86f8af44XXXXXXXXXXX",
      "agent_status": "online",
      "asset": 0,
      "detect_result": "risk",
      "enterprise_project_name": "default",
      "group_name": "as(All projects)",
      "host_id": "host_id",
      "host_name": "host_name",
      "host_status": "ACTIVE",
      "intrusion": 0,
      "policy_group_id": "ce4d5e95-0cbf-4102-9c77-ef1bcb6b35aa",
      "policy_group_name": "tenant_linux_enterprise_default_policy_group (All projects)",
      "private_ip": "192.168.0.114",
      "protect_interrupt": false,
      "protect_status": "opened",
      "public_ip": "100.85.218.122",
      "resource_id": "ef5eb4fd-7376-48ac-886f-16fd057776f3",
      "vulnerability": 14
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
