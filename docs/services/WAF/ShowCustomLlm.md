# ShowCustomLlm

查询自定义大模型详情

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/aiguard/custom-llms/{{llmId}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --llmId
    required    string    path    **参数解释：**
    自定义大模型ID
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 请求示例

```bash
hcloud WAF ShowCustomLlm --cli-profile=profileName --project_id=value --llmId=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    自定义大模型ID
  name
    string    自定义大模型名称
  description
    string    自定义大模型描述
  model_name
    string    模型名称
  protocol
    string    协议类型
  url
    string    API地址
  referenced_policies.[N].policy_id
    string    策略ID
  referenced_policies.[N].policy_name
    string    策略名称
  create_time
    integer    创建时间
  update_time
    integer    更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": 0,
  "description": "string",
  "id": "string",
  "model_name": "string",
  "name": "string",
  "protocol": "string",
  "referenced_policies": [
    {
      "policy_id": "string",
      "policy_name": "string"
    }
  ],
  "update_time": 0,
  "url": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
