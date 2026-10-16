# ListUserPolicies

查询用户策略。

Kafka实例开启SASL功能后，才支持查询用户策略功能。

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/{{engine}}/instances/{{instance_id}}/users/{{user_name}}/access-policy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --engine
    required    string    path    **参数解释**：
    消息引擎。
    **约束限制**：
    不涉及。
    **取值范围**：
    kafka
    **默认取值**：
    kafka
  --instance_id
    required    string    path    **参数解释**：
    实例ID。获取方法如下：调用“查询所有实例列表”接口，从响应体中获取实例ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --user_name
    required    string    path    **参数解释**：
    用户名。
    **约束限制**：
    不涉及。
    **取值范围**：
    已经创建的用户名。
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud Kafka ListUserPolicies --cli-profile=profileName --project_id=value --engine=value --instance_id=value --user_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  user_name
    string    **参数解释**：
    用户名。
    **取值范围**：
    不涉及。
  total
    integer    **参数解释**：
    用户权限总数。
    **取值范围**：
    不涉及。
  policies.[N].resource_type
    string    **参数解释**：
    资源类型。
    **取值范围**：
    - TOPIC：表示资源类型为Topic。
  policies.[N].resource_name
    string    **参数解释**：
    资源名称。
    **取值范围**：
    - 已有的Topic名称。
    - 符合Topic名称规则的前缀。
    - “*”表示匹配所有的Topic。
  policies.[N].pattern_type
    string    **参数解释**：
    匹配方式。
    **取值范围**：
    - LITERAL：完全匹配。
    - PREFIXED：前缀匹配。
  policies.[N].access_policy
    string    **参数解释**：
    权限类型。
    **取值范围**：
    - all：拥有发布、订阅权限。
    - pub：拥有发布权限。
    - sub：拥有订阅权限。
  policies.[N].acl_permission_type
    string    **参数解释**：
    Acl权限类型。
    **取值范围**：
    - ALLOW：允许用户进行某种操作。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "policies": [
    {
      "access_policy": "sub",
      "acl_permission_type": "ALLOW",
      "pattern_type": "LITERAL",
      "resource_name": "topic1",
      "resource_type": "TOPIC"
    },
    {
      "access_policy": "pub",
      "acl_permission_type": "ALLOW",
      "pattern_type": "PREFIXED",
      "resource_name": "prefix",
      "resource_type": "TOPIC"
    },
    {
      "access_policy": "all",
      "acl_permission_type": "ALLOW",
      "pattern_type": "LITERAL",
      "resource_name": "*",
      "resource_type": "TOPIC"
    }
  ],
  "total": 3,
  "user_name": "user_name_1"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
