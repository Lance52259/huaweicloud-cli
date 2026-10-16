# ShowDdmDetail

查询实例详情V3

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数解释**：
    
    实例ID，此参数是实例的唯一标识。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，后缀为in09，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
```

## 请求示例

```bash
hcloud DDM ShowDdmDetail --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instances.[N].id
    string    **参数解释**：
    
    实例ID，此参数是实例的唯一标识。
    
    **参数范围**：
    
    只能由英文字母、数字组成，后缀为in09，长度为36个字符。
  instances.[N].name
    string    **参数解释**：
    
    实例名称。
    
    **参数范围**：
    
    不涉及。
  instances.[N].alias
    string    **参数解释**：
    
    实例别名。
    
    **参数范围**：
    
    不涉及。
  instances.[N].project_id
    string    **参数解释**：
    
    租户在某一Region下的project ID。
    
    获取方法请参见[获取项目ID](https://support.huaweicloud.com/api-ddm/ddm_api_01_0063.html)。
    
    **参数范围**：
    
    只能由英文字母、数字组成，且长度为32个字符。
  instances.[N].cluster_mode
    string    **参数解释**：
    
    集群模式。
    
    **参数范围**：
    
    不涉及。
  instances.[N].status
    string    **参数解释**：
    
    状态。
    
    **参数范围**：
    
    不涉及。
  instances.[N].bpdomain_id
    string    **参数解释**：
    
    bpdomain_id。
    
    **参数范围**：
    
    不涉及。
  instances.[N].user_id
    string    **参数解释**：
    
    账户ID。
    
    **参数范围**：
    
    不涉及。
  instances.[N].datastore_version
    string    **参数解释**：
    
    数据库版本。
    
    **参数范围**：
    
    不涉及。
  instances.[N].datastore_type
    string    **参数解释**：
    
    数据库类型。
    
    **参数范围**：
    
    不涉及。
  instances.[N].create_at
    string    **参数解释**：
    
    创建时间。
    
    **参数范围**：
    
    不涉及。
  instances.[N].update_at
    string    **参数解释**：
    
    更新时间。
    
    **参数范围**：
    
    不涉及。
  instances.[N].delete_at
    string    **参数解释**：
    
    删除时间。
    
    **参数范围**：
    
    不涉及。
  instances.[N].new_version_available
    boolean    **参数解释**：
    
    是否有版本可升级。
    
    **参数范围**：
    
    不涉及。
  instances.[N].rollback_version_available
    boolean    **参数解释**：
    
    是否有版本可回滚。
    
    **参数范围**：
    
    不涉及。
  instances.[N].degrade_version_available
    boolean    **参数解释**：
    
    是否有版本可降级。
    
    **参数范围**：
    
    不涉及。
  instances.[N].public_ip
    string    **参数解释**：
    
    公共ip。
    
    **参数范围**：
    
    不涉及。
  instances.[N].port
    string    **参数解释**：
    
    端口。
    
    **参数范围**：
    
    不涉及。
  instances.[N].create_fail_error_code
    string    **参数解释**：
    
    创建失败原因编码。
    
    **参数范围**：
    
    不涉及。
  instances.[N].time_zone
    string    **参数解释**：
    
    时区。
    
    **参数范围**：
    
    不涉及。
  instances.[N].pay_model
    string    **参数解释**：
    
    付费模式。
    
    **参数范围**：
    
    不涉及。
  instances.[N].order_id
    string    **参数解释**：
    
    订单ID。
    
    **参数范围**：
    
    不涉及。
  instances.[N].period
    integer    **参数解释**：
    
    周期。
    
    **参数范围**：
    
    不涉及。
  instances.[N].is_frozen
    boolean    **参数解释**：
    
    是否冻结。
    
    **参数范围**：
    
    不涉及。
  instances.[N].frozen_time
    string    **参数解释**：
    
    冻结时间。
    
    **参数范围**：
    
    不涉及。
  instances.[N].actions.[N].action
    string    **参数解释**：
    
    锁。
    
    **参数范围**：
    
    不涉及。
  instances.[N].only_default_group
    boolean    **参数解释**：
    
    是否只有默认组。
    
    **参数范围**：
    
    不涉及。
  instances.[N].groups.[N].id
    string    **参数解释**：
    
    组ID。
    
    **参数范围**：
    
    不涉及。
  instances.[N].groups.[N].name
    string    **参数解释**：
    
    名称。
    
    **参数范围**：
    
    不涉及。
  instances.[N].groups.[N].role
    string    **参数解释**：
    
    角色。
    
    **参数范围**：
    
    不涉及。
  instances.[N].groups.[N].endpoint
    string    **参数解释**：
    
    组ip。
    
    **参数范围**：
    
    不涉及。
  instances.[N].groups.[N].ipv6_endpoint
    string    **参数解释**：
    
    ipv6。
    
    **参数范围**：
    
    不涉及。
  instances.[N].groups.[N].node_count
    integer    **参数解释**：
    
    节点数量。
    
    **参数范围**：
    
    不涉及。
  instances.[N].groups.[N].load_balance
    boolean    **参数解释**：
    
    负载均衡。
    
    **参数范围**：
    
    不涉及。
  instances.[N].groups.[N].is_default_group
    boolean    **参数解释**：
    
    是否默认组。
    
    **参数范围**：
    
    不涉及。
  instances.[N].groups.[N].extend_map.{*}
    string    **参数解释**：
    
    其他信息。
    
    **参数范围**：
    
    不涉及。
  instances.[N].groups.[N].nodes.[N].id
    string    **参数解释**：
    
    节点ID。
    
    **参数范围**：
    
    不涉及。
  instances.[N].groups.[N].nodes.[N].status
    string    **参数解释**：
    
    状态。
    
    **参数范围**：
    
    不涉及。
  instances.[N].groups.[N].nodes.[N].name
    string    **参数解释**：
    
    名称。
    
    **参数范围**：
    
    不涉及。
  instances.[N].groups.[N].nodes.[N].az_code
    string    **参数解释**：
    
    可用区编码。
    
    **参数范围**：
    
    不涉及。
  instances.[N].groups.[N].nodes.[N].actions.[N].action
    string    **参数解释**：
    
    锁。
    
    **参数范围**：
    
    不涉及。
  instances.[N].groups.[N].nodes.[N].subnet_id
    string    **参数解释**：
    
    子网ID。
    
    **参数范围**：
    
    不涉及。
  instances.[N].extend_map.{*}
    string    **参数解释**：
    
    其他信息。
    
    **参数范围**：
    
    不涉及。
  instances.[N].tags_info
    object    **参数解释**：
    
    标签信息。
    
    **参数范围**：
    
    不涉及。
  instances.[N].admin_user_name
    string    **参数解释**：
    
    管理员账号。
    
    **参数范围**：
    
    不涉及。
  instances.[N].eip_binding_info
    object    **参数解释**：
    
    绑定eip信息。
    
    **参数范围**：
    
    不涉及。
  instances.[N].enable_ssl
    integer    **参数解释**：
    
    是否支持ssl。
    
    **参数范围**：
    
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instances": [
    {
      "actions": null,
      "admin_user_name": "",
      "alias": null,
      "create_at": "2026-01-06T07:08:54Z",
      "create_fail_error_code": null,
      "datastore_type": null,
      "datastore_version": "3.1.5.0",
      "degrade_version_available": true,
      "eip_binding_info": null,
      "enable_ssl": 0,
      "extend_map": {
        "az_code": "cn-southwest-244a",
        "az_description": "cn-southwest-244a",
        "engine_id": "389d4df6-xxxx-xxxx-xxxx-7e7dd9e71783",
        "enterprise_project_id": "0",
        "security_group_id": "7932c40f-xxxx-xxxx-xxxx-383e38b9cd49",
        "subnet_id": "064ffac9-xxxx-xxxx-xxxx-35d4d7ec695d",
        "vpc_id": "50dd8a41-xxxx-xxxx-xxxx-2fce22655cb0"
      },
      "frozen_time": null,
      "groups": [
        {
          "endpoint": "172.16.229.244:5066",
          "extend_map": {
            "architecture": "X86",
            "cbc_flavor_code": "ddm.c6.xlarge.2",
            "cpu_num": "4",
            "flavor_primary_key_id": "a615922f-xxxx-xxxx-xxxx-a595185febba",
            "ip_list": "172.16.229.244,172.16.229.244",
            "mem_num": "8",
            "node_count": "2",
            "node_id_list": "6556b2367fxxxxxxxxxxc9c322e76c63no09,0dda57c1c7xxxxxxxxxx603f8914ab0bno09",
            "node_status": "normal,normal",
            "subnet_id": "064ffac9-xxxx-xxxx-xxxx-35d4d7ec695d",
            "subnet_id_list": "064ffac9-xxxx-xxxx-xxxx-35d4d7ec695d"
          },
          "id": "d98da7e4cdxxxxxxxxxx507742c7c627gr09",
          "ipv6_endpoint": null,
          "is_default_group": true,
          "load_balance": false,
          "name": "group-default",
          "node_count": 2,
          "nodes": [
            {
              "actions": null,
              "az_code": "cn-southwest-244a",
              "id": "6556b2367fxxxxxxxxxxc9c322e76c63no09",
              "name": "ddm-jdk-cert2_node_02",
              "status": "normal",
              "subnet_id": "064ffac9-xxxx-xxxx-xxxx-35d4d7ec695d"
            },
            {
              "actions": null,
              "az_code": "cn-southwest-244a",
              "id": "0dda57c1c7xxxxxxxxxx603f8914ab0bno09",
              "name": "ddm-jdk-cert2_node_01",
              "status": "normal",
              "subnet_id": "064ffac9-xxxx-xxxx-xxxx-35d4d7ec695d"
            }
          ],
          "role": "rw"
        }
      ],
      "id": "da1cdf532fxxxxxxxxxx730401dabe25in09",
      "is_frozen": false,
      "name": "ddm-jdk-cert2",
      "new_version_available": true,
      "only_default_group": true,
      "order_id": null,
      "pay_model": "0",
      "period": null,
      "port": "5066",
      "public_ip": null,
      "rollback_version_available": false,
      "status": "normal",
      "tags_info": {
        "sys_tags": [
          {
            "key": "_sys_enterprise_project_id",
            "value": "0"
          }
        ],
        "tags": []
      },
      "time_zone": "UTC+08:00",
      "update_at": "2026-01-14T13:22:03Z"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.280001",
  "error_msg": "Parameter error."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.200412",
  "error_msg": "Server failure."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
