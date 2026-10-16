# ListLoadbalancerFeature

查询指定ELB实例的特性配置情况。

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/elb/loadbalancers/{{loadbalancer_id}}/features`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --loadbalancer_id
    required    string    path    **参数解释**：负载均衡器ID。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
```

## 请求示例

```bash
hcloud ELB ListLoadbalancerFeature/v3 --cli-profile=profileName --project_id=value --loadbalancer_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  features.[N].feature
    string    **参数解释**：特性名称。
    
    **取值范围**：不涉及
  features.[N].type
    string    **参数解释**：特性值(value字段)的类型，如：INT，表示整型。
    
    **取值范围**：不涉及
  features.[N].value
    string    **参数解释**：特性值。如开关类型的特性取值true/false，表示特性开启关闭；配额类型的特性取值整数，表示限制配额。
    
    **取值范围**：不涉及
  request_id
    string    **参数解释**：请求ID。
    
    **取值范围**：由数字、小写字母和中划线（-）组成的字符串，自动生成。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "features": [
    {
      "feature": "update_elastic_flavor",
      "type": "BOOL",
      "value": "true"
    },
    {
      "feature": "tcpssl",
      "type": "BOOL",
      "value": "true"
    },
    {
      "feature": "dnat_forward_mode_enable",
      "type": "BOOL",
      "value": "true"
    },
    {
      "feature": "upgrade_l4_resource_package",
      "type": "BOOL",
      "value": "false"
    },
    {
      "feature": "upgrade_l7_resource_package",
      "type": "BOOL",
      "value": "false"
    },
    {
      "feature": "l7policy_cors",
      "type": "BOOL",
      "value": "true"
    },
    {
      "feature": "l7policy_traffic_limit",
      "type": "BOOL",
      "value": "true"
    },
    {
      "feature": "listener_qos",
      "type": "BOOL",
      "value": "true"
    },
    {
      "feature": "l7_traffic_mirror",
      "type": "BOOL",
      "value": "true"
    },
    {
      "feature": "traffic_mirror_enable",
      "type": "BOOL",
      "value": "true"
    },
    {
      "feature": "nat64_enable",
      "type": "BOOL",
      "value": "true"
    },
    {
      "feature": "multi_eip",
      "type": "BOOL",
      "value": "true"
    },
    {
      "feature": "multi_vip",
      "type": "BOOL",
      "value": "true"
    }
  ],
  "request_id": "d8e8d908-1f54-46da-b254-45203bc1115d"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
