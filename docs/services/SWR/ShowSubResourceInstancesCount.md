# ShowSubResourceInstancesCount

按照标签检索子资源数量

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/{{resource_type}}/{{resource_id}}/{{sub_resource_type}}/resource-instances/count`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --resource_id
    required    string    path    资源id
  --resource_type
    required    string    path    资源类型，支持的资源类型为：instances
  --sub_resource_type
    required    string    path    子资源类型，支持的子资源类型为：namespaces
  --tags.[N].key
    optional    string    body    标签键，最大长度128个unicode字符。 key不能为空。
  --tags.[N].values.[N]
    optional    array<string>    body    标签值列表，每个值最大长度255个unicode字符，校验和使用之前先trim 前后半角空格。value可为空数组但不可缺省。如果values为空列表，则表示any_value（查询任意value）。value之间为或的关系。。
```

## 请求示例

1. 执行 `hcloud SWR ShowSubResourceInstancesCount --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SWR ShowSubResourceInstancesCount --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "tags": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ]
  },
  "path": {
    "project_id": "value",
    "resource_id": "value",
    "resource_type": "value",
    "sub_resource_type": "value"
  }
}
```

```bash
hcloud SWR ShowSubResourceInstancesCount --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    资源数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "total_count": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
