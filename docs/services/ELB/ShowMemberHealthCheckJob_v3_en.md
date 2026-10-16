# ShowMemberHealthCheckJob

This API is used to query the results of a backend server check task.

- Service: ELB (ELB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/elb/members/check/jobs/{{job_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --job_id
    required    string    path    **Definition**: Specifies the task ID returned by the API for creating a backend server check task.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
```

## Examples

```bash
hcloud ELB ShowMemberHealthCheckJob/v3 --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  member_check.status
    string    **Definition**: Specifies the status of a backend server check task.
    
    **Range**:
    - **processed**: The check task is complete.
    - **processing**: The check task is in progress.
    **failed**: The check task failed.
  member_check.result.config.check_result
    boolean    **Definition**: Specifies the check result.
    
    **Range**: **true** indicates that the check is passed, and **false** indicates that the check is not passed.
  member_check.result.config.check_items.[N].name
    string    **Definition**: Specifies the check item name.
    
    **Range**: N/A
  member_check.result.config.check_items.[N].reason
    string    **Definition**: Specifies the exception cause.
    
    **Range**: N/A
  member_check.result.config.check_items.[N].severity
    string    **Definition**: Specifies the exception severity, which can be **Major** (severe) or **Tips** (informational).
    
    **Range**: N/A
  member_check.result.config.check_items.[N].subject
    string    **Definition**: Specifies the check type. **config** indicates configuration check.
    
    **Range**: N/A
  member_check.result.config.check_items.[N].job_id
    string    **Definition**: Specifies the task ID.
    
    **Range**: N/A
  member_check.result.config.check_items.[N].reason_template
    string    **Definition**: Specifies the exception reason template.
    
    **Range**: N/A
  member_check.result.config.check_items.[N].reason_params.[N]
    array<string>    **Definition**: Specifies the exception variables, which are used to dynamically generate exception causes based on the exception cause template.
    
    **Range**: N/A
  member_check.result.config.check_status
    string    **Definition**: Specifies the status of each group of check items in a backend server check task.
    
    **Range**:
    - **processed**: The check task is complete.
    - **processing**: The check task is in progress.
    **failed**: The check task failed.
  member_check.result.acl.check_result
    boolean    **Definition**: Specifies the check result.
    
    **Range**: **true** indicates that the check is passed, and **false** indicates that the check is not passed.
  member_check.result.acl.check_items.[N].name
    string    **Definition**: Specifies the check item name.
    
    **Range**: N/A
  member_check.result.acl.check_items.[N].reason
    string    **Definition**: Specifies the exception cause.
    
    **Range**: N/A
  member_check.result.acl.check_items.[N].severity
    string    **Definition**: Specifies the exception severity, which can be **Major** (severe) or **Tips** (informational).
    
    **Range**: N/A
  member_check.result.acl.check_items.[N].subject
    string    **Definition**: Specifies the check type. **config** indicates configuration check.
    
    **Range**: N/A
  member_check.result.acl.check_items.[N].job_id
    string    **Definition**: Specifies the task ID.
    
    **Range**: N/A
  member_check.result.acl.check_items.[N].reason_template
    string    **Definition**: Specifies the exception reason template.
    
    **Range**: N/A
  member_check.result.acl.check_items.[N].reason_params.[N]
    array<string>    **Definition**: Specifies the exception variables, which are used to dynamically generate exception causes based on the exception cause template.
    
    **Range**: N/A
  member_check.result.acl.check_status
    string    **Definition**: Specifies the status of each group of check items in a backend server check task.
    
    **Range**:
    - **processed**: The check task is complete.
    - **processing**: The check task is in progress.
    **failed**: The check task failed.
  member_check.result.security_group.check_result
    boolean    **Definition**: Specifies the check result.
    
    **Range**: **true** indicates that the check is passed, and **false** indicates that the check is not passed.
  member_check.result.security_group.check_items.[N].name
    string    **Definition**: Specifies the check item name.
    
    **Range**: N/A
  member_check.result.security_group.check_items.[N].reason
    string    **Definition**: Specifies the exception cause.
    
    **Range**: N/A
  member_check.result.security_group.check_items.[N].severity
    string    **Definition**: Specifies the exception severity, which can be **Major** (severe) or **Tips** (informational).
    
    **Range**: N/A
  member_check.result.security_group.check_items.[N].subject
    string    **Definition**: Specifies the check type. **config** indicates configuration check.
    
    **Range**: N/A
  member_check.result.security_group.check_items.[N].job_id
    string    **Definition**: Specifies the task ID.
    
    **Range**: N/A
  member_check.result.security_group.check_items.[N].reason_template
    string    **Definition**: Specifies the exception reason template.
    
    **Range**: N/A
  member_check.result.security_group.check_items.[N].reason_params.[N]
    array<string>    **Definition**: Specifies the exception variables, which are used to dynamically generate exception causes based on the exception cause template.
    
    **Range**: N/A
  member_check.result.security_group.check_status
    string    **Definition**: Specifies the status of each group of check items in a backend server check task.
    
    **Range**:
    - **processed**: The check task is complete.
    - **processing**: The check task is in progress.
    **failed**: The check task failed.
  member_check.created_at
    string    **Definition**: Specifies the task creation time.
    
    **Range**: N/A
  member_check.updated_at
    string    **Definition**: Specifies the task update time.
    
    **Range**: N/A
  member_check.job_id
    string    **Definition**: Specifies the task ID.
  member_check.check_item_total_num
    integer    **Definition**: Specifies the total number of check items.
    
    **Range**: N/A
  member_check.check_item_finished_num
    integer    **Definition**: Specifies the number of checked items.
    
    **Range**: N/A
  member_check.listener_id
    string    **Definition**: Specifies the ID of a listener to query the status of the backend servers that are associated with this listener.
    
    **Range**: N/A
  member_check.member_id
    string    **Definition**: Specifies the backend server ID.
    
    **Range**: N/A
  request_id
    string    **Definition**: Specifies the request ID.
    
    **Range**: The value is automatically generated, and can contain characters including digits, lowercase letters, and hyphens (-).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "member_check": {
    "check_item_finished_num": 17,
    "check_item_total_num": 17,
    "created_at": "2024-12-08T07:55:04Z",
    "job_id": "919221ce-0011-4558-81ca-2866e6e68a27",
    "listener_id": "b445cc43-02d7-4863-9481-283b7fb1c222",
    "member_id": "02272819-5655-4c6b-892b-105604f6aea0",
    "result": {
      "acl": {
        "check_items": [
          {
            "job_id": "919221ce-0011-4558-81ca-2866e6e68a27",
            "name": "acl_check_hc_protocol_egress",
            "reason": null,
            "reason_params": [],
            "reason_template": "healthCheck {$hm_id}'s protocol is {$hc_protocol}, but the transport layer protocol corresponding to the protocol {$trans_protocol} is not allowed by ACL {$acl_id} egress policies",
            "severity": "Major",
            "subject": "networkAcl"
          },
          {
            "job_id": "919221ce-0011-4558-81ca-2866e6e68a27",
            "name": "acl_check_hc_dest_port_egress",
            "reason": null,
            "reason_params": [],
            "reason_template": "healthCheck destination port may not allowed by ACL {$acl_id} egress policies, it is recommended to open all destination ports",
            "severity": "Major",
            "subject": "networkAcl"
          },
          {
            "job_id": "919221ce-0011-4558-81ca-2866e6e68a27",
            "name": "acl_check_hc_dest_ip_egress",
            "reason": null,
            "reason_params": [],
            "reason_template": "healthCheck destination IP {$dest_ip} is not allowed by ACL {$acl_id} egress policies",
            "severity": "Major",
            "subject": "networkAcl"
          },
          {
            "job_id": "919221ce-0011-4558-81ca-2866e6e68a27",
            "name": "acl_check_hc_source_port_egress",
            "reason": null,
            "reason_params": [],
            "reason_template": "healthCheck source port {$source_port} is not allowed by ACL {$acl_id} egress policies",
            "severity": "Major",
            "subject": "networkAcl"
          },
          {
            "job_id": "919221ce-0011-4558-81ca-2866e6e68a27",
            "name": "acl_check_hc_source_ip_egress",
            "reason": null,
            "reason_params": [],
            "reason_template": "healthCheck source IP {$source_ip} is not allowed by ACL {$acl_id} egress policies",
            "severity": "Major",
            "subject": "networkAcl"
          },
          {
            "job_id": "919221ce-0011-4558-81ca-2866e6e68a27",
            "name": "acl_check_hc_protocol_ingress",
            "reason": null,
            "reason_params": [],
            "reason_template": "healthCheck {$hm_id}'s protocol is {$hc_protocol}, but the transport layer protocol corresponding to the protocol {$trans_protocol} is not allowed by ACL {$acl_id} ingress policies",
            "severity": "Major",
            "subject": "networkAcl"
          },
          {
            "job_id": "919221ce-0011-4558-81ca-2866e6e68a27",
            "name": "acl_check_hc_dest_port_ingress",
            "reason": null,
            "reason_params": [],
            "reason_template": "healthCheck destination port {$dest_port} is not allowed by ACL {$acl_id} ingress policies",
            "severity": "Major",
            "subject": "networkAcl"
          },
          {
            "job_id": "919221ce-0011-4558-81ca-2866e6e68a27",
            "name": "acl_check_hc_dest_ip_ingress",
            "reason": null,
            "reason_params": [],
            "reason_template": "healthCheck destination IP {$dest_ip} is not allowed by ACL {$acl_id} ingress policies",
            "severity": "Major",
            "subject": "networkAcl"
          },
          {
            "job_id": "919221ce-0011-4558-81ca-2866e6e68a27",
            "name": "acl_check_hc_source_port_ingress",
            "reason": null,
            "reason_params": [],
            "reason_template": "healthCheck source port may not allowed by ACL {$acl_id} ingress policies, it is recommended to open all destination ports",
            "severity": "Tips",
            "subject": "networkAcl"
          },
          {
            "job_id": "919221ce-0011-4558-81ca-2866e6e68a27",
            "name": "acl_check_hc_source_ip_ingress",
            "reason": null,
            "reason_params": [],
            "reason_template": "healthCheck source IP {$source_ip} is not allowed by ACL {$acl_id} ingress policies",
            "severity": "Major",
            "subject": "networkAcl"
          }
        ],
        "check_result": true,
        "check_status": "processed"
      },
      "config": {
        "check_items": [
          {
            "job_id": "919221ce-0011-4558-81ca-2866e6e68a27",
            "name": "check_hc_config_port",
            "reason": null,
            "reason_params": [],
            "reason_template": "healthCheck {$hm_id}'s protocolPort {$protocol_port} is different from member port {$member_port}",
            "severity": "Tips",
            "subject": "config"
          }
        ],
        "check_result": true,
        "check_status": "processed"
      },
      "security_group": {
        "check_items": [
          {
            "job_id": "919221ce-0011-4558-81ca-2866e6e68a27",
            "name": "security_group_check_hc_protocol_egress",
            "reason": null,
            "reason_params": [],
            "reason_template": "healthCheck {$hm_id}'s protocol is {$hc_protocol}, but the transport layer protocol corresponding to the protocol {$transport_protocol} is not allowed by securityGroup {$security_group_id} egress rules",
            "severity": "Major",
            "subject": "securityGroup"
          },
          {
            "job_id": "919221ce-0011-4558-81ca-2866e6e68a27",
            "name": "security_group_check_hc_port_egress",
            "reason": null,
            "reason_params": [],
            "reason_template": "healthCheck dest port {$dest_port} is not allowed by securityGroup {$security_group_id} egress rules",
            "severity": "Major",
            "subject": "securityGroup"
          },
          {
            "job_id": "919221ce-0011-4558-81ca-2866e6e68a27",
            "name": "security_group_check_hc_source_ip_egress",
            "reason": null,
            "reason_params": [],
            "reason_template": "healthCheck source IP {$source_ip} is not allowed by securityGroup {$security_group_id} egress rules",
            "severity": "Major",
            "subject": "securityGroup"
          },
          {
            "job_id": "919221ce-0011-4558-81ca-2866e6e68a27",
            "name": "security_group_check_hc_protocol_ingress",
            "reason": null,
            "reason_params": [],
            "reason_template": "healthCheck {$hm_id}'s protocol is {$hc_protocol}, but the transport layer protocol corresponding to the protocol {$transport_protocol} is not allowed by securityGroup {$security_group_id} ingress rules",
            "severity": "Major",
            "subject": "securityGroup"
          },
          {
            "job_id": "919221ce-0011-4558-81ca-2866e6e68a27",
            "name": "security_group_check_hc_port_ingress",
            "reason": null,
            "reason_params": [],
            "reason_template": "healthCheck dest port {$dest_port} is not allowed by securityGroup {$security_group_id} ingress rules",
            "severity": "Major",
            "subject": "securityGroup"
          },
          {
            "job_id": "919221ce-0011-4558-81ca-2866e6e68a27",
            "name": "security_group_check_hc_source_ip_ingress",
            "reason": null,
            "reason_params": [],
            "reason_template": "healthCheck source IP {$source_ip} is not allowed by securityGroup {$security_group_id} ingress rules",
            "severity": "Major",
            "subject": "securityGroup"
          }
        ],
        "check_result": true,
        "check_status": "processed"
      }
    },
    "status": "processed",
    "updated_at": "2024-12-08T07:55:05Z"
  },
  "request_id": "5980e624-dc64-46b9-8d74-e5834655dab5"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
