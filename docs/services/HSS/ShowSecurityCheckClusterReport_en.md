# ShowSecurityCheckClusterReport

This API is used to query the security check report information of a cluster.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/security-check/containers/cluster-reports/{{report_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --x-language
    optional    string    header    language
  --report_id
    required    string    path    **Definition**
    ID of the cluster security check report.
    **Constraints**
    N/A
    **Range**
    Length: 1 to 64 characters
    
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
hcloud HSS ShowSecurityCheckClusterReport --cli-profile=profileName --project_id=value --report_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  scan_time
    integer    **Definition**
    Evaluated on
    **Range**
    N/A
  cluster_id
    string    **Definition**
    Cluster ID.
    **Range**
    N/A
  cluster_name
    string    **Definition**
    Cluster Name
    **Range**
    N/A
  cluster_category
    string    **Definition**
    Cluster type.
    **Range**
    - **CCE**: CCE standard cluster
    - **Turbo**: CCE Turbo cluster
  local_image_vul_num
    integer    **Definition**
    Number of local image vulnerabilities
    **Range**
    N/A
  risk_config_num
    integer    **Definition**
    Number of baseline risks
    **Range**
    N/A
  privileged_container_num
    integer    **Definition**
    Number of privileged containers
    **Range**
    N/A
  pod_num
    integer    **Definition**
    Number of pods
    **Range**
    N/A
  host_num
    integer    **Definition**
    Number of nodes.
    **Range**
    N/A
  container_num
    integer    **Definition**
    Containers
    **Range**
    N/A
  port_num
    integer    **Definition**
    Port Quantity
    **Range**
    N/A
  process_num
    integer    **Definition**
    Number of processes.
    **Range**
    N/A
  app_num
    integer    **Definition**
    Pieces of software.
    **Range**
    N/A
  local_image_vul_list.[N].local_image_name
    string    **Definition**
    Local image name
    **Range**
    N/A
  local_image_vul_list.[N].local_image_version
    string    **Definition**
    Local image version
    **Range**
    N/A
  local_image_vul_list.[N].local_image_size
    integer    **Definition**
    Local image size
    **Range**
    N/A
  local_image_vul_list.[N].vul_name
    string    **Definition**
    Vulnerability name.
    **Range**
    N/A
  local_image_vul_list.[N].app_name
    string    **Definition**
    Software name
    **Range**
    N/A
  local_image_vul_list.[N].app_version
    string    **Definition**
    Software version
    **Range**
    N/A
  local_image_vul_list.[N].severity_level
    string    **Definition**
    Vulnerability risk level
    **Range**
    - **High**: high-risk vulnerability
    - **Medium**: medium-risk vulnerability
    - **Low**: low-risk vulnerability
  local_image_vul_list.[N].solution
    string    **Definition**
    Solution to fix the vulnerability.
    **Range**
    N/A
  local_image_vul_list.[N].vul_description
    string    **Definition**
    Vulnerability description.
    **Range**
    N/A
  baseline_detection_list.[N].severity
    string    **Definition**
    Baseline risk level.
    **Range**
    - **High**: high-risk baseline
    - **Medium**: medium-risk baseline
    - **Low**: low-risk baseline
  baseline_detection_list.[N].check_name
    string    **Definition**
    Baseline Name
    **Range**
    N/A
  baseline_detection_list.[N].check_type
    string    **Definition**
    Baseline Type
    **Range**
    N/A
  baseline_detection_list.[N].standard
    string    **Definition**
    Standard type.
    **Range**
    
    - **hw_standard**: cloud security practice
    - **cn_standard**: DJCP MLPS compliance
    - **cis_standard**: general security standard
  baseline_detection_list.[N].check_rule_num
    integer    **Definition**
    Check Items
    **Range**
    N/A
  baseline_detection_list.[N].failed_rule_num
    integer    **Definition**
    Number of risk items.
    **Range**
    N/A
  baseline_detection_list.[N].check_type_desc
    string    **Definition**
    Baseline description
    **Range**
    N/A
  baseline_detection_list.[N].baseline_item_list.[N].severity
    string    **Definition**
    Specifies the risk level of a check item.
    **Range**
    - **High**: high-risk
    - **Medium**: medium-risk
    - **Low**: low-risk
  baseline_detection_list.[N].baseline_item_list.[N].check_item
    string    **Definition**
    Check Item
    **Range**
    N/A
  baseline_detection_list.[N].baseline_item_list.[N].check_description
    string    **Definition**
    Check Item Description
    **Range**
    N/A
  baseline_detection_list.[N].baseline_item_list.[N].check_remediation
    string    **Definition**
    Suggestion
    **Range**
    N/A
  privileged_container_list.[N].container_name
    string    **Definition**
    Container name
    **Range**
    N/A
  privileged_container_list.[N].container_id
    string    **Definition**
    Container ID
    **Range**
    N/A
  privileged_container_list.[N].container_status
    string    **Definition**
    Container status.
    **Range**
    - **running**: running
    - **terminated**: stopped
  privileged_container_list.[N].pod_name
    string    **Definition**
    Pod name.
    **Range**
    N/A
  privileged_container_list.[N].host_name
    string    **Definition**
    Node name.
    **Range**
    N/A
  privileged_container_list.[N].private_ip
    string    **Definition**
    Private IP address.
    **Range**
    N/A
  privileged_container_list.[N].public_ip
    string    **Definition**
    EIP.
    **Range**
    N/A
  privileged_container_list.[N].event_abstract
    string    **Definition**
    Event summary
    **Range**
    N/A
  port_list.[N].port
    integer    **Definition**
    Port number.
    **Range**
    N/A
  port_list.[N].container_id
    string    **Definition**
    Container ID
    **Range**
    N/A
  port_list.[N].container_name
    string    **Definition**
    Container name
    **Range**
    N/A
  port_list.[N].pod_name
    string    **Definition**
    Pod name
    **Range**
    N/A
  port_list.[N].host_name
    string    **Definition**
    Node name.
    **Range**
    N/A
  port_list.[N].private_ip
    string    **Definition**
    Private IP address.
    **Range**
    N/A
  port_list.[N].public_ip
    string    **Definition**
    EIP.
    **Range**
    N/A
  port_list.[N].path
    string    **Definition**
    Program file
    **Range**
    N/A
  port_list.[N].pid
    integer    **Definition**
    Process ID
    **Range**
    N/A
  port_list.[N].laddr
    string    **Definition**
    Listening IP address.
    **Range**
    N/A
  app_list.[N].app_name
    string    **Definition**
    Software name
    **Range**
    N/A
  app_list.[N].app_version
    string    **Definition**
    Software version
    **Range**
    N/A
  app_list.[N].container_id
    string    **Definition**
    Container ID
    **Range**
    N/A
  app_list.[N].container_name
    string    **Definition**
    Container name.
    **Range**
    N/A
  app_list.[N].host_name
    string    **Definition**
    Node name.
    **Range**
    N/A
  app_list.[N].private_ip
    string    **Definition**
    Private IP address.
    **Range**
    N/A
  app_list.[N].public_ip
    string    **Definition**
    EIP.
    **Range**
    N/A
  app_list.[N].update_time
    integer    **Definition**
    Update time.
    **Range**
    N/A
  app_list.[N].recent_scan_time
    integer    **Definition**
    Last scan time.
    **Range**
    N/A
  process_list.[N].container_id
    string    **Definition**
    Container ID
    **Range**
    N/A
  process_list.[N].container_name
    string    **Definition**
    Container name
    **Range**
    N/A
  process_list.[N].host_name
    string    **Definition**
    Node name.
    **Range**
    N/A
  process_list.[N].private_ip
    string    **Definition**
    Private IP address.
    **Range**
    N/A
  process_list.[N].public_ip
    string    **Definition**
    EIP.
    **Range**
    N/A
  process_list.[N].start_time
    integer    **Definition**
    Start time.
    **Range**
    N/A
  process_list.[N].pid
    integer    **Definition**
    Process ID
    **Range**
    N/A
  process_list.[N].permission
    string    **Definition**
    File permissions
    **Range**
    N/A
  process_list.[N].user_name
    string    **Definition**
    User who starts the execution.
    **Range**
    N/A
  process_list.[N].launch_params
    string    **Definition**
    Startup parameter.
    **Range**
    N/A
  process_list.[N].hash
    string    **Definition**
    File hashes.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "app_list": [],
  "app_num": 1,
  "baseline_detection_list": [],
  "cluster_category": "CCE",
  "cluster_id": "27716-6331ef-02c62-11958-f55d39",
  "cluster_name": "test-cluster",
  "container_num": 1,
  "host_num": 1,
  "local_image_vul_list": [
    {
      "app_name": "test-app",
      "app_version": "1.0.0",
      "local_image_name": "test-image",
      "local_image_size": 10,
      "local_image_version": "1.0.0",
      "severity_level": "Low",
      "solution": "solution",
      "vul_description": "description",
      "vul_name": "test-vul"
    }
  ],
  "local_image_vul_num": 1,
  "pod_num": 1,
  "port_list": [],
  "port_num": 1,
  "privileged_container_list": [],
  "privileged_container_num": 1,
  "process_list": [],
  "process_num": 1,
  "risk_config_num": 1,
  "scan_time": 1745051197000
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
