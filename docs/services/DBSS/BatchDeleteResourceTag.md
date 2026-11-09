# BatchDeleteResourceTag

批量删除资源标签

- 云服务：DBSS（DBSS）
- 接口版本：v1
- 请求方式：`DELETE /v1/{{project_id}}/{{resource_type}}/{{resource_id}}/tags/delete`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --resource_id
    required    string    path    **参数解释**：
     资源ID。可在查询实例列表接口的resource_id字段获取。
    **约束限制**：
    不涉及
    **取值范围**：
    以查询实例列表接口获取值为准，字符长度32-64。
    **默认取值**：
    不涉及
  --resource_type
    required    string    path    **参数解释**：
     资源类型。
    **约束限制**：
    不涉及
    **取值范围**：
     - auditInstance：审计 
    **默认取值**：
    不涉及
  --sys_tags.[N].key
    optional    string    body    键。最大长度128个字符。
  --sys_tags.[N].value
    optional    string    body    值。每个值最大长度255个字符。
  --tags.[N].key
    optional    string    body    键。最大长度128个字符。
  --tags.[N].value
    optional    string    body    值。每个值最大长度255个字符。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DBSS BatchDeleteResourceTag --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DBSS BatchDeleteResourceTag --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "sys_tags": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "resource_id": "value",
    "resource_type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DBSS BatchDeleteResourceTag --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 204）字段：

```text
  
    string    无返回内容
```

## 输出示例

### 成功响应示例（HTTP 204）

```json
"string"
```
### 错误响应示例（HTTP 400）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
