# ListObsBuckets

查询OBS桶列表

- 云服务：LakeFormation（LakeFormation）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/obs/buckets`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    分页一页显示数
  --offset
    optional    integer    query    分页查询时的偏移量
```

## 请求示例

```bash
hcloud LakeFormation ListObsBuckets --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  buckets.[N].id
    string    obs桶id
  buckets.[N].name
    string    obs桶名
  buckets.[N].creation_date
    string    obs桶创建时间
  buckets.[N].location
    string    所属region
  total
    integer    obs桶总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "buckets": [
    {
      "creation_date": "2022-06-01T09:32:01.487+00:00",
      "id": "555d9e8999c94705be3d7edb70a3199a",
      "location": "cn-north-7",
      "name": "lakeformation"
    },
    {
      "creation_date": "2022-06-07T03:20:39.120+00:00",
      "id": "555d9e8999c94705be3d7edb70a3199a",
      "location": "cn-north-7",
      "name": "lakeformation-test"
    },
    {
      "creation_date": "2022-08-02T09:36:37.193+00:00",
      "id": "555d9e8999c94705be3d7edb70a3199a",
      "location": "cn-north-7",
      "name": "test-bk"
    }
  ],
  "total": 3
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
