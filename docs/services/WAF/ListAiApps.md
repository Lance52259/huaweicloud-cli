# ListAiApps

获取AI应用列表，支持过滤和分页

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/aiguard/aiapps`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    **参数解释：**
    最大返回条目数
    **约束限制：**
    不涉及
    **取值范围：**
    1-100
    **默认取值：**
    10
  --name
    optional    string    query    **参数解释：**
    按应用名称过滤
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --offset
    optional    integer    query    **参数解释：**
    跳过的条目数
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    0
  --policy_id
    optional    string    query    **参数解释：**
    按策略ID过滤
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --protect_status
    optional    integer    query    **参数解释：**
    按防护状态过滤
    **约束限制：**
    不涉及
    **取值范围：**
    0(禁用), 1(启用)
    **默认取值：**
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud WAF ListAiApps --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF ListAiApps --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "name": "value",
    "offset": 1,
    "policy_id": "value",
    "protect_status": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud WAF ListAiApps --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总条目数
  items.[N].id
    string    AI应用ID
  items.[N].name
    string    AI应用名称
  items.[N].description
    string    应用描述
  items.[N].api_sign
    string    API签名
  items.[N].protect_status
    integer    防护状态（0：禁用，1：启用）
  items.[N].policy.id
    string    策略ID
  items.[N].policy.name
    string    策略名称
  items.[N].policy.description
    string    策略描述
  items.[N].create_time
    integer    创建时间戳（毫秒Unix时间戳）
  items.[N].update_time
    integer    更新时间戳（毫秒Unix时间戳）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "api_sign": "string",
      "create_time": 0,
      "description": "string",
      "id": "string",
      "name": "string",
      "policy": {
        "description": "string",
        "id": "string",
        "name": "string"
      },
      "protect_status": 0,
      "update_time": 0
    }
  ],
  "total": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
