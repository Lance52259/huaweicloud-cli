# CreatePrivateSnat

创建SNAT规则。

- 云服务：NAT（NAT）
- 接口版本：v2
- 请求方式：`POST /v3/{{project_id}}/private-nat/snat-rules`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --snat_rule.gateway_id
    required    string    body    私网NAT网关实例的ID。
  --snat_rule.transit_ip_ids.[N]
    required    array<string>    body    功能说明：中转IP的ID的列表。
    取值约束：中转IP的ID个数不能超过1个。
  --snat_rule.cidr
    optional    string    body    功能说明：规则匹配的CIDR。取值约束：与virsubnet_id参数二选一。
  --snat_rule.description
    optional    string    body    SNAT规则的描述。长度范围小于等于255个字符，不能包含“<”和“>”。
  --snat_rule.virsubnet_id
    optional    string    body    功能说明：规则匹配的子网的ID。
    取值约束：与cidr参数二选一。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud NAT CreatePrivateSnat --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud NAT CreatePrivateSnat --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "snat_rule": {
      "cidr": "string",
      "description": "snat rule description",
      "gateway_id": "0adefb29-a6c2-48a5-8637-2be67fa03fec",
      "transit_ip_ids": [
        {}
      ],
      "virsubnet_id": "3faa719d-6d18-4ccb-a5c7-33e65a09663e"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud NAT CreatePrivateSnat --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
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
  request_id
    string    请求ID。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "request_id": "2937502e-73f9-4ba5-ae75-2293a0b35fb8",
  "snat_rule": {
    "cidr": "",
    "created_at": "2019-10-22T03:31:19",
    "description": "snat rule description",
    "gateway_id": "80da6f26-94eb-4537-97f0-5a56f4d04cfb",
    "id": "af4dbb83-7ca0-4ed1-b28b-668c1f9c6b81",
    "project_id": "cfa563efb77d4b6d9960781d82530fd8",
    "status": "ACTIVE",
    "transit_ip_associations": [
      {
        "transit_ip_address": "172.20.1.10",
        "transit_ip_id": "36a3049a-1682-48b3-b1cf-cb986a3350ef"
      }
    ],
    "updated_at": "2019-10-22T03:31:19",
    "virsubnet_id": "5b9ea497-727d-4ad0-a99e-3984b3f5aaed"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
