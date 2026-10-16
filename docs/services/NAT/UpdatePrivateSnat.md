# UpdatePrivateSnat

更新指定的SNAT规则。

- 云服务：NAT（NAT）
- 接口版本：v2
- 请求方式：`PUT /v3/{{project_id}}/private-nat/snat-rules/{{snat_rule_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --snat_rule_id
    required    string    path    SNAT规则的ID。
  --snat_rule.description
    optional    string    body    SNAT规则的描述。长度范围小于等于255个字符，不能包含“<”和“>”。
  --snat_rule.transit_ip_ids.[N]
    optional    array<string>    body    中转IP的ID的列表。
```

## 请求示例

1. 执行 `hcloud NAT UpdatePrivateSnat --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud NAT UpdatePrivateSnat --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "snat_rule": {
      "description": "value",
      "transit_ip_ids": [
        {}
      ]
    }
  },
  "path": {
    "project_id": "value",
    "snat_rule_id": "value"
  }
}
```

```bash
hcloud NAT UpdatePrivateSnat --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求ID。
  snat_rule.id
    string    SNAT规则的ID。
  snat_rule.project_id
    string    项目的ID。
  snat_rule.gateway_id
    string    私网NAT网关实例的ID。
  snat_rule.cidr
    string    功能说明：规则匹配的CIDR。
    取值约束：
    - 与virsubnet_id参数二选一。
    - cidr不能与已有snat规则的网段相同。
  snat_rule.virsubnet_id
    string    功能说明：规则匹配的子网的ID。
    取值约束：与cidr参数二选一。
  snat_rule.description
    string    SNAT规则的描述。长度范围小于等于255个字符，不能包含“<”和“>”。
  snat_rule.transit_ip_associations.[N].transit_ip_id
    string    中转IP的ID。
  snat_rule.transit_ip_associations.[N].transit_ip_address
    string    中转IP地址。
  snat_rule.created_at
    string    SNAT规则的创建时间，遵循UTC时间，格式是yyyy-mm-ddThh:mm:ssZ。
  snat_rule.updated_at
    string    SNAT规则的更新时间，遵循UTC时间，格式是yyyy-mm-ddThh:mm:ssZ。
  snat_rule.enterprise_project_id
    string    企业项目id
  snat_rule.status
    string    私网NAT的SNAT规则状态。
    取值为：
    - ACTIVE：正常运行
    - FROZEN：冻结
    - INACTIVE：不可用
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "15bd32b2-1464-4817-b559-444d22499f6c",
  "snat_rule": {
    "cidr": "10.1.1.64/30",
    "created_at": "2019-10-22T03:31:19",
    "description": "my_snat_rule_update",
    "gateway_id": "80da6f26-94eb-4537-97f0-5a56f4d04cfb",
    "id": "af4dbb83-7ca0-4ed1-b28b-668c1f9c6b81",
    "project_id": "cfa563efb77d4b6d9960781d82530fd8",
    "status": "ACTIVE",
    "transit_ip_associations": [
      {
        "transit_ip_address": "172.20.1.98",
        "transit_ip_id": "bbe7c2e7-3bad-445b-a067-b30acce66053"
      }
    ],
    "updated_at": "2019-10-22T03:39:52",
    "virsubnet_id": ""
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
