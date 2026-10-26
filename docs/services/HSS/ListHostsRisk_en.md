# ListHostsRisk

This API is used to query the ECS risk status.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/host-management/hosts-risk`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --host_id_list
    required    array<string>    query    Server ID list.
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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListHostsRisk --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListHostsRisk --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "host_id_list": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListHostsRisk --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Total
  data_list.[N].host_id
    string    Server ID
  data_list.[N].agent_status
    string    Agent status. Its value can be:
      - not_installed
      - online
      - offline
      - install_failed
      - installing
  data_list.[N].install_result_code
    string    Installation result. The options are as follows:
      - install_succeed
      - network_access_timeout: Connection timed out. Network error.
      - invalid_port
      - auth_failed: The authentication failed due to incorrect password.
      - permission_denied: Insufficient permissions.
      - no_available_vpc: There is no server with an online agent in the current VPC.
      - install_exception
      - invalid_param: Incorrect parameter.
      - install_failed
      - package_unavailable
      - os_type_not_support: Incorrect OS type
      - os_arch_not_support: Incorrect OS architecture
  data_list.[N].version
    string    HSS edition. Its value can be:
      - hss.version.null: none
      - hss.version.basic: basic edition
      - hss.version.advanced: professional edition
      - hss.version.enterprise: enterprise edition
      - hss.version.premium: premium edition
      - hss.version.wtp: WTP edition
      - hss.version.container.enterprise: container edition
  data_list.[N].protect_status
    string    Protection status. It can be:
    - closed
    - opened
  data_list.[N].detect_result
    string    Server scan result. The options are as follows:
    - undetected
    - clean: No risk is detected.
    - risk: Risks are detected.
    - scanning
  data_list.[N].asset
    integer    Asset risks
  data_list.[N].vulnerability
    integer    Vulnerabilities
  data_list.[N].baseline
    integer    Unsafe settings
  data_list.[N].intrusion
    integer    Intrusion risks
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "agent_status": "online",
      "asset": 11,
      "baseline": 11,
      "detect_result": "clean",
      "host_id": "xxx",
      "install_result_code": "install_succeed",
      "intrusion": 11,
      "protect_status": "opened",
      "version": "hss.version.basic",
      "vulnerability": 11
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
