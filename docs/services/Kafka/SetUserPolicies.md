# SetUserPolicies

创建/删除用户策略。

Kafka实例开启SASL功能后，才支持创建/删除用户策略。

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/{{engine}}/instances/{{instance_id}}/users/{{user_name}}/access-policy`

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
  --action
    optional    string    body    **参数解释**：
    操作名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    - create：提交创建用户策略任务。
    - delete：提交删除用户策略任务。
    **默认取值**：
    不涉及。
  --policies.[N].access_policy
    optional    string    body    **参数解释**：
    权限类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    - all：拥有发布、订阅权限。
    - pub：拥有发布权限。
    - sub：拥有订阅权限。
    **默认取值**：
    不涉及。
  --policies.[N].pattern_type
    optional    string    body    **参数解释**：
    匹配方式。
    **约束限制**：
    不涉及。
    **取值范围**：
    - LITERAL：完全匹配。
    - PREFIXED：前缀匹配。
    **默认取值**：
    不涉及。
  --policies.[N].resource_name
    optional    string    body    **参数解释**：
    资源名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    - 已有的Topic名称。
    - 符合Topic名称规则的前缀。
    - “*”表示匹配所有的Topic。
    **默认取值**：
    不涉及。
  --policies.[N].resource_type
    optional    string    body    **参数解释**：
    资源类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    - TOPIC：表示资源类型为Topic。
    **默认取值**：
    TOPIC
```

## 请求示例

1. 执行 `hcloud Kafka SetUserPolicies --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Kafka SetUserPolicies --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": "value",
    "policies": [
      {
        "access_policy": "value",
        "pattern_type": "value",
        "resource_name": "value",
        "resource_type": "value"
      }
    ]
  },
  "path": {
    "engine": "value",
    "instance_id": "value",
    "project_id": "value",
    "user_name": "value"
  }
}
```

```bash
hcloud Kafka SetUserPolicies --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    **参数解释**：
    后台任务ID。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "8a2c259182ab0e9d0182ab1882560010"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
