# UpdateCustomLlm

更新自定义大模型

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/aiguard/custom-llms/{{llmId}}`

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
  --api_key
    optional    string    body    API密钥
  --description
    optional    string    body    自定义大模型描述
  --model_name
    optional    string    body    模型名称
  --name
    optional    string    body    自定义大模型名称
  --protocol
    optional    string    body    协议类型
  --url
    optional    string    body    API地址
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud WAF UpdateCustomLlm --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF UpdateCustomLlm --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "api_key": "string",
    "description": "string",
    "model_name": "string",
    "name": "string",
    "protocol": "string",
    "url": "string"
  },
  "path": {
    "llmId": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud WAF UpdateCustomLlm --cli-profile=profileName --cli-jsonInput=request.json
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
