# BatchCreateOrDeleteTags

- 功能介绍：批量添加或删除凭据标签。

- 云服务：CSMS（CSMS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/csms/{{secret_id}}/tags/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud CSMS BatchCreateOrDeleteTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSMS BatchCreateOrDeleteTags --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": "value",
    "sequence": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "secret_id": "value"
  }
}
```

```bash
hcloud CSMS BatchCreateOrDeleteTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
