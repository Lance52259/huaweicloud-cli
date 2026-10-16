# ListObsObject

查询obs桶对象列表

- 云服务：LakeFormation（LakeFormation）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/obs/buckets/{{bucket_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --bucket_name
    required    string    path    obs桶名称
  --limit
    required    integer    query    单次查询条数
  --marker
    optional    string    query    查询起始object名称
  --prefix
    optional    string    query    搜索前缀
```

## 请求示例

1. 执行 `hcloud LakeFormation ListObsObject --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LakeFormation ListObsObject --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "bucket_name": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value",
    "prefix": "value"
  }
}
```

```bash
hcloud LakeFormation ListObsObject --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  object_names.[N]
    array<string>    object名称列表
  location
    string    region编码
  prefix
    string    搜索前缀
  bucket_name
    string    obs桶名
  next_marker
    string    下一个object起始位置
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "bucket_name": "lakeformation",
  "location": "cn-north-7",
  "object_name": [
    "aaa/",
    "test/"
  ],
  "prefix": ""
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "common.01000001",
  "error_msg": "failed to read http request, please check your input, code: 400, reason: Type mismatch., cause: TypeMismatchException"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error": {
    "code": "403",
    "message": "X-Auth-Token is invalid in the request",
    "title": "Forbidden"
  },
  "error_code": "403",
  "error_msg": "X-Auth-Token is invalid in the request",
  "title": "Forbidden"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "common.01000001",
  "error_msg": "response status exception, code: 404"
}
```
### 错误响应示例（HTTP 408）

```json
{
  "error_code": "common.00000408",
  "error_msg": "timeout exception occurred"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "common.00000500",
  "error_msg": "internal error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
