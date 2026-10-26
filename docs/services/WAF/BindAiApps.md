# BindAiApps

更新策略绑定的 AI 应用（支持多个，全量更新）

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/aiguard/policies/{{policy_id}}/bind-ai-apps`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --policy_id
    required    string    path    **参数解释：**
    策略 ID
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --app_ids.[N]
    optional    array<string>    body    绑定的 AI 应用 ID 列表
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud WAF BindAiApps --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF BindAiApps --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "app_ids": [
      {}
    ]
  },
  "path": {
    "policy_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud WAF BindAiApps --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    策略 ID
  name
    string    策略名称
  bind_ai_apps.[N].id
    string    AI 应用 ID
  bind_ai_apps.[N].name
    string    AI 应用名称
  create_time
    integer    创建时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "bind_ai_apps": [
    {
      "id": "string",
      "name": "string"
    }
  ],
  "create_time": 0,
  "id": "50d6d179c041409b905f53d948d10693",
  "name": "12389"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
