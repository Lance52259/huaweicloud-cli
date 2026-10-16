# ListInstanceTags

获取制品仓库的Tag列表

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`GET /v2/instances/{{instance_id}}/namespaces/{{namespace_name}}/repositories/{{repository_name}}/tags`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --instance_id
    required    string    path    企业仓库实例ID
  --namespace_name
    required    string    path    命名空间名称
  --repository_name
    required    string    path    仓库名称
  --is_accessory
    optional    boolean    query    是否返回制品附件，默认为true
  --limit
    optional    integer    query    返回条数，默认为10，最大值为100。**注意：offset和limit参数需要配套使用，offset必须为0或者为limit的倍数。**
  --offset
    optional    integer    query    起始索引，默认值为0。**注意：offset和limit参数需要配套使用，offset必须为0或者为limit的倍数。**
```

## 请求示例

1. 执行 `hcloud SWR ListInstanceTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SWR ListInstanceTags --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "namespace_name": "value",
    "repository_name": "value"
  },
  "query": {
    "is_accessory": true,
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud SWR ListInstanceTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tags.[N].name
    string    版本名称
  tags.[N].artifact_id
    integer    关联的制品ID
  tags.[N].digest
    string    关联的制品摘要
  tags.[N].id
    integer    版本ID
  tags.[N].repository_id
    integer    制品仓库仓库ID
  tags.[N].type
    string    制品类型，比如IMAGE
  tags.[N].namespace_id
    integer    命名空间ID
  tags.[N].media_type
    string    制品MIME类型
  tags.[N].manifest_media_type
    string    制品元数据MIME类型
  tags.[N].pull_time
    string    最近一次拉取时间
  tags.[N].push_time
    string    最近一次上传时间
  tags.[N].size
    integer    制品大小，单位：Byte
  total
    integer    制品总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "tags": [
      {
        "artifact_id": 1978,
        "digest": "sha256:3ee2a6bffb6dfec67be23fd0f6c0e8a48620277582e01800b4ad3c03ad0d9489",
        "id": 3804,
        "manifest_media_type": "application/vnd.docker.distribution.manifest.v2+json",
        "media_type": "application/vnd.docker.container.image.v1+json",
        "name": "latest",
        "namespace_id": 87,
        "pull_time": "0001-01-01T00:00:00.000Z",
        "push_time": "2021-02-03T10:22:11.840Z",
        "repository_id": 402,
        "size": 8049952,
        "type": "IMAGE"
      }
    ],
    "total": 1
  }
]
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
