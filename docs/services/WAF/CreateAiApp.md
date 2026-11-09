# CreateAiApp

创建具有指定名称、描述、API签名和策略的新AI应用

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/aiguard/aiapps`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --name
    required    string    body    AI应用名称
  --api_sign
    optional    string    body    API签名
  --description
    optional    string    body    应用描述
  --policy_id
    optional    string    body    要与应用关联的策略ID
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud WAF CreateAiApp --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF CreateAiApp --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "api_sign": "string",
    "description": "AI application for content moderation",
    "name": "My AI App",
    "policy_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud WAF CreateAiApp --cli-profile=profileName --cli-jsonInput=request.json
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
  apiSign
    string    API签名
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apiSign": "string",
  "createTime": 0,
  "description": "string",
  "id": "string",
  "name": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
