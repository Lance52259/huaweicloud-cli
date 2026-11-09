# UpdateStrategy

修改策略

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`PUT /v2/{{domain_id}}/tenant/rule-sets/{{rule_set_id}}/update`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    租户ID
  --rule_set_id
    required    string    path    策略ID
  --name
    required    string    body    **参数解释**：
    策略名称。
    **约束限制**：
    策略名称仅支持中文、大小写英文字母、数字、‘-’、‘_’。
    **取值范围**：
    不超过128个字符。
    **默认取值**：
    不涉及。
  --rules.[N].id
    optional    string    body    **参数解释**：
    规则ID，规则的唯一标识，通过[分页获取规则列表](ListRule.xml)接口获取，data.id即为规则ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    32位字符，由数字和字母组成。
    **默认取值**：
    不涉及。
  --rules.[N].is_valid
    optional    boolean    body    **参数解释**：
    规则启用状态。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：启用。
    - false：不启用。
    **默认取值**：
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsPipeline UpdateStrategy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsPipeline UpdateStrategy --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "name": "静态检查模板①号",
    "rules": [
      {
        "id": "3e000ae59d934d859c6c3ba3d435c5fc",
        "is_valid": true
      }
    ]
  },
  "path": {
    "domain_id": "value",
    "rule_set_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsPipeline UpdateStrategy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "rule_set_id": "6cb18ee5ca1c48caa335706e0e5ee288",
  "status": true
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
