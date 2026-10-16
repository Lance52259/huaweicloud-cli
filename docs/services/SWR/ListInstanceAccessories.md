# ListInstanceAccessories

获取制品附件列表

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/namespaces/{{namespace_name}}/repositories/{{repository_name}}/artifacts/{{reference}}/accessories`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    企业仓库实例ID
  --namespace_name
    required    string    path    命名空间名称
  --reference
    required    string    path    制品摘要
  --repository_name
    required    string    path    制品名称
  --limit
    optional    integer    query    返回条数，默认为10，最大值为100。**注意：offset和limit参数需要配套使用，offset必须为0或者为limit的倍数。**
  --offset
    optional    integer    query    起始索引，默认值为0。**注意：offset和limit参数需要配套使用，offset必须为0或者为limit的倍数。**
  --type
    optional    string    query    附件类型，支持的附件类型有：signature.cosign
```

## 请求示例

1. 执行 `hcloud SWR ListInstanceAccessories --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SWR ListInstanceAccessories --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "namespace_name": "value",
    "project_id": "value",
    "reference": "value",
    "repository_name": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "type": "value"
  }
}
```

```bash
hcloud SWR ListInstanceAccessories --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  accessories.[N].id
    integer    附件ID
  accessories.[N].artifact_id
    integer    附件制品ID
  accessories.[N].subject_artifact_id
    integer    附件所属的父制品ID.
  accessories.[N].size
    integer    附件的大小
  accessories.[N].digest
    string    附件的sha256值
  accessories.[N].type
    string    附件的类型
  accessories.[N].created_at
    string    附件的创建时间
  total
    integer    制品附件总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "accessories": [
    {
      "artifact_id": 1545,
      "created_at": "2022-11-12T01:23:53.522Z",
      "digest": "sha256:41e7031f751aa3b8eaeaa94cf73af943a77bc50f26bb36043c710253a6345a8a",
      "id": 2,
      "size": 558,
      "subject_artifact_id": 448,
      "type": "signature.cosign"
    }
  ],
  "total": 1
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
