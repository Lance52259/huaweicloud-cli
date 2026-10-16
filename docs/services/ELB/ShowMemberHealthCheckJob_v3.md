# ShowMemberHealthCheckJob

查询后端服务器检测任务的结果。

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/elb/members/check/jobs/{{job_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --job_id
    required    string    path    **参数解释**：创建后端服务器检测任务的接口返回的job_id。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
```

## 请求示例

```bash
hcloud ELB ShowMemberHealthCheckJob/v3 --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  member_check.status
    string    **参数解释**：检查任务状态。
    
    **取值范围**：
    - processed：检查任务执行完成。
    - processing：检查任务执行中。
    - failed：检查任务执行失败。
  member_check.result.config.check_result
    boolean    **参数解释**：检查结果。
    
    **取值范围**：true表示检查通过，false为检查不通过。
  member_check.result.config.check_items.[N].name
    string    **参数解释**：检查项名称。
    
    **取值范围**：不涉及
  member_check.result.config.check_items.[N].reason
    string    **参数解释**：异常原因。
    
    **取值范围**：不涉及
  member_check.result.config.check_items.[N].severity
    string    **参数解释**：重要级别，分为Major(严重)和Tips(提示)。
    
    **取值范围**：不涉及
  member_check.result.config.check_items.[N].subject
    string    **参数解释**：检查类别，config表示配置检查。
    
    **取值范围**：不涉及
  member_check.result.config.check_items.[N].job_id
    string    **参数解释**：任务ID。
    
    **取值范围**：不涉及
  member_check.result.config.check_items.[N].reason_template
    string    **参数解释**：异常原因模板。
    
    **取值范围**：不涉及
  member_check.result.config.check_items.[N].reason_params.[N]
    array<string>    **参数解释**：异常结果变量参数表，用于结合异常原因模板动态生成异常原因。
    
    **取值范围**：不涉及
  member_check.result.config.check_status
    string    **参数解释**：分组检查任务状态。
    
    **取值范围**：
    - processed：检查任务执行完成。
    - processing：检查任务执行中。
    - failed：检查任务执行失败。
  member_check.result.acl.check_result
    boolean    **参数解释**：检查结果。
    
    **取值范围**：true表示检查通过，false为检查不通过。
  member_check.result.acl.check_items.[N].name
    string    **参数解释**：检查项名称。
    
    **取值范围**：不涉及
  member_check.result.acl.check_items.[N].reason
    string    **参数解释**：异常原因。
    
    **取值范围**：不涉及
  member_check.result.acl.check_items.[N].severity
    string    **参数解释**：重要级别，分为Major(严重)和Tips(提示)。
    
    **取值范围**：不涉及
  member_check.result.acl.check_items.[N].subject
    string    **参数解释**：检查类别，config表示配置检查。
    
    **取值范围**：不涉及
  member_check.result.acl.check_items.[N].job_id
    string    **参数解释**：任务ID。
    
    **取值范围**：不涉及
  member_check.result.acl.check_items.[N].reason_template
    string    **参数解释**：异常原因模板。
    
    **取值范围**：不涉及
  member_check.result.acl.check_items.[N].reason_params.[N]
    array<string>    **参数解释**：异常结果变量参数表，用于结合异常原因模板动态生成异常原因。
    
    **取值范围**：不涉及
  member_check.result.acl.check_status
    string    **参数解释**：分组检查任务状态。
    
    **取值范围**：
    - processed：检查任务执行完成。
    - processing：检查任务执行中。
    - failed：检查任务执行失败。
  member_check.result.security_group.check_result
    boolean    **参数解释**：检查结果。
    
    **取值范围**：true表示检查通过，false为检查不通过。
  member_check.result.security_group.check_items.[N].name
    string    **参数解释**：检查项名称。
    
    **取值范围**：不涉及
  member_check.result.security_group.check_items.[N].reason
    string    **参数解释**：异常原因。
    
    **取值范围**：不涉及
  member_check.result.security_group.check_items.[N].severity
    string    **参数解释**：重要级别，分为Major(严重)和Tips(提示)。
    
    **取值范围**：不涉及
  member_check.result.security_group.check_items.[N].subject
    string    **参数解释**：检查类别，config表示配置检查。
    
    **取值范围**：不涉及
  member_check.result.security_group.check_items.[N].job_id
    string    **参数解释**：任务ID。
    
    **取值范围**：不涉及
  member_check.result.security_group.check_items.[N].reason_template
    string    **参数解释**：异常原因模板。
    
    **取值范围**：不涉及
  member_check.result.security_group.check_items.[N].reason_params.[N]
    array<string>    **参数解释**：异常结果变量参数表，用于结合异常原因模板动态生成异常原因。
    
    **取值范围**：不涉及
  member_check.result.security_group.check_status
    string    **参数解释**：分组检查任务状态。
    
    **取值范围**：
    - processed：检查任务执行完成。
    - processing：检查任务执行中。
    - failed：检查任务执行失败。
  member_check.created_at
    string    **参数解释**：任务创建时间。
    
    **取值范围**：不涉及
  member_check.updated_at
    string    **参数解释**：任务更新时间。
    
    **取值范围**：不涉及
  member_check.job_id
    string    **参数解释**：任务ID。
  member_check.check_item_total_num
    integer    **参数解释**：检查项总个数。
    
    **取值范围**：不涉及
  member_check.check_item_finished_num
    integer    **参数解释**：已检查完成的检查项个数。
    
    **取值范围**：不涉及
  member_check.listener_id
    string    **参数解释**：后端服务器所关联的监听器，查询在该监听器下后端服务器的状态。
    
    **取值范围**：不涉及
  member_check.member_id
    string    **参数解释**：后端服务器ID。
    
    **取值范围**：不涉及
  request_id
    string    **参数解释**：请求ID。
    
    **取值范围**：由数字、小写字母和中划线（-）组成的字符串，自动生成。
```

## 输出示例

### 成功响应示例（HTTP 200）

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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
