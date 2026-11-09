# NeutronAddFirewallRule

插入一条网络ACL规则到某一网络ACL策略中。

- 云服务：VPC（VPC）
- 接口版本：v2
- 请求方式：`PUT /v2.0/fwaas/firewall_policies/{{firewall_policy_id}}/insert_rule`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --firewall_policy_id
    required    string    path    网络ACL防火墙策略ID
  --firewall_rule_id
    required    string    body    功能说明：网络ACL规则ID
  --insert_after
    optional    string    body    insert_after参数表示已经和某个policy关联的rule，新的rule将会直接被插入到insert_after参数指定的rule后面。如果insert_after和insert_before都被指定了，insert_after参数值将被忽略。
  --insert_before
    optional    string    body    insert_before参数表示已经和某个policy关联的rule，新的firewall rule将会直接被插入到insert_ before参数指定的firewall rule前面。如果insert_after和insert_before都被指定了，insert_after参数值将被忽略。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud VPC NeutronAddFirewallRule/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPC NeutronAddFirewallRule/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "firewall_rule_id": "a7dea4c9-21db-4640-aaca-da0209c9ad62",
    "insert_after": "a7dea4c9-21db-4640-aaca-da0209c9ad62",
    "insert_before": "a7dea4c9-21db-4640-aaca-da0209c9ad62"
  },
  "path": {
    "firewall_policy_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud VPC NeutronAddFirewallRule/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    功能说明：网络ACL策略ID
  name
    string    功能说明：网络ACL策略名称
  description
    string    功能说明：网络ACL策略的描述信息
    取值范围：0-255个字符
  firewall_rules.[N]
    array<string>    功能说明：网络ACL策略关联的规则的ID列表
  audited
    boolean    功能说明：每次policy或者它相关的rule有变动，该参数将会被置为False
  public
    boolean    功能说明：网络ACL策略是否对其他网络ACL策略可见
    取值范围：true(可见)、false(不可见)
  tenant_id
    string    功能说明：网络ACL策略所属项目ID
  project_id
    string    功能说明：网络ACL策略所属项目ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "audited": false,
  "description": "",
  "firewall_rules": [
    "b8243448-cb3c-496e-851c-dadade4c161b",
    "0f82b221-8cd6-44bd-9dfc-0e118fa7b6b1"
  ],
  "id": "afc52ce9-5305-4ec9-9feb-44feb8330341",
  "name": "test-policy",
  "project_id": "23c8a121505047b6869edf39f3062712",
  "public": false,
  "tenant_id": "23c8a121505047b6869edf39f3062712"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
