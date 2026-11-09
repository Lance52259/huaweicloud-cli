# BatchCreateOrDeleteTags

- 功能介绍：批量添加或删除凭据标签。

- 云服务：CSMS（CSMS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/csms/{{secret_id}}/tags/action`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --secret_id
    required    string    path    凭据ID
  --action
    required    string    body    操作标识：
    仅限于“create”和“delete”。
  --tags.[N].key
    required    string    body    标签的名称。
    同一个凭据，一个标签键只能对应一个标签值；不同的凭据可以使用相同的标签键。
    用户最多可以给单个凭据添加20个标签。
    
    约束：取值范围为1到128个字符，满足正则匹配"^((?!\\s)(?!_sys_)[\\p{L}\\p{Z}\\p{N}_.:=+\\-@]*)(?<!\\s)$"
  --sequence
    optional    string    body    请求消息序列号，36字节序列号。
    例如：919c82d4-8046-4722-9094-35c3c6524cff
  --tags.[N].value
    optional    string    body    标签的值。
    
    约束：取值范围不超过255个字符，满足正则匹配"^([\\p{L}\\p{Z}\\p{N}_.:\\/=+\\-@]*)$"
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CSMS BatchCreateOrDeleteTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSMS BatchCreateOrDeleteTags --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "action": "string",
    "sequence": "string",
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "secret_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CSMS BatchCreateOrDeleteTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error": "string"
}
```
### 错误响应示例（HTTP 502）

```json
{
  "error": "string"
}
```
### 错误响应示例（HTTP 504）

```json
{
  "error": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
