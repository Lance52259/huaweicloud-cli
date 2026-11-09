# CreateApplication

租户可通过该接口创建应用，每个租户允许创建应用个数可以通过“获取允许创建的资源数量”接口获取。其中租户ID就是用户的账号ID。

- 云服务：DocZip（DocZip）
- 接口版本：v1
- 请求方式：`POST /v1/tenants/application`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --tenant_id
    required    string    header    **参数解释**：
    用户租户ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    [1-50]个字符。
    **默认取值**：
    不涉及。
  --icon_url
    required    string    body    **参数解释**：
    应用图标，当前仅支持预置应用图标，取值为0~9的数字，分别标识第1到第10张预置图标。
    **约束限制**：
    0~9的数字。
    **取值范围**：
    [1-200]个字符。
    **默认取值**：
    不涉及。
  --name
    required    string    body    **参数解释**：
    应用名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    [1-200]个字符。
    **默认取值**：
    不涉及。
  --description
    optional    string    body    **参数解释**：
    应用描述。
    **约束限制**：
    不涉及。
    **取值范围**：
    [1-200]个字符。
    **默认取值**：
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DocZip CreateApplication --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DocZip CreateApplication --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "string",
    "icon_url": "string",
    "name": "string"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DocZip CreateApplication --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  application_id
    string    **参数解释**：
    应用ID。
    **取值范围**：
    [1-256]个字符。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "application_id": "20260417144703853-867X-BQUVXKDZO"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
