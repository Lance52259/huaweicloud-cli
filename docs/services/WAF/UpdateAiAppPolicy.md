# UpdateAiAppPolicy

更新AI应用关联的策略

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/aiguard/aiapps/{{app_id}}/policy`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_id
    required    string    path    **参数解释：**
    AI应用ID
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --policy_id
    required    string    body    要与应用关联的策略ID
```

## 请求示例

```bash
hcloud WAF UpdateAiAppPolicy --cli-profile=profileName --project_id=value --app_id=value --policy_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    AI应用ID
  name
    string    AI应用名称
  description
    string    应用描述
  createTime
    integer    创建时间戳（毫秒Unix时间戳）
  protectStatus
    integer    防护状态（0：禁用，1：启用）
  policy.id
    string    策略ID
  policy.name
    string    策略名称
  policy.description
    string    策略描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "createTime": 0,
  "description": "string",
  "id": "string",
  "name": "string",
  "policy": {
    "description": "string",
    "id": "string",
    "name": "string"
  },
  "protectStatus": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
