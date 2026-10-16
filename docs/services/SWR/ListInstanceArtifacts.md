# ListInstanceArtifacts

获取制品版本列表

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/namespaces/{{namespace_name}}/repositories/{{repository_name}}/artifacts`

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
  --repository_name
    required    string    path    仓库名称
  --limit
    optional    integer    query    返回条数，默认为10，最大值为100。**注意：offset和limit参数需要配套使用，offset必须为0或者为limit的倍数。**
  --offset
    optional    integer    query    起始索引，默认值为0。**注意：offset和limit参数需要配套使用，offset必须为0或者为limit的倍数。**
  --tags
    optional    string    query    制品包含版本，模糊匹配条件
  --type
    optional    string    query    制品类型
```

## 请求示例

1. 执行 `hcloud SWR ListInstanceArtifacts --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SWR ListInstanceArtifacts --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "namespace_name": "value",
    "project_id": "value",
    "repository_name": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "tags": "value",
    "type": "value"
  }
}
```

```bash
hcloud SWR ListInstanceArtifacts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  artifacts.[N].digest
    string    制品摘要
  artifacts.[N].id
    integer    制品ID
  artifacts.[N].repository_id
    integer    仓库ID
  artifacts.[N].repository_name
    string    仓库名称
  artifacts.[N].type
    string    制品类型
  artifacts.[N].namespace_id
    integer    命名空间ID
  artifacts.[N].media_type
    string    制品MIME类型
  artifacts.[N].manifest_media_type
    string    制品元数据MIME类型
  artifacts.[N].pull_time
    string    最近一次拉取时间
  artifacts.[N].push_time
    string    最近一次上传时间
  artifacts.[N].size
    integer    制品大小，单位：Byte
  artifacts.[N].tags.[N].id
    integer    Tag ID
  artifacts.[N].tags.[N].repository_id
    integer    制品仓库ID
  artifacts.[N].tags.[N].artifact_id
    integer    制品版本ID
  artifacts.[N].tags.[N].name
    string    tag名称
  artifacts.[N].tags.[N].push_time
    string    tag的上传时间
  artifacts.[N].tags.[N].pull_time
    string    tag的下载时间
  total
    integer    制品总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "artifacts": [
    {
      "digest": "sha256:88c944609af7a85c8c2a822a5fc50702570d126f9883c0831f5122849f5cebf4",
      "id": 242,
      "manifest_media_type": "application/vnd.docker.distribution.manifest.v2+json",
      "media_type": "application/vnd.docker.container.image.v1+json",
      "namespace_id": 7,
      "pull_time": "2025-08-27T12:30:01.396Z",
      "push_time": "2025-07-23T08:27:47.327Z",
      "repository_id": 37,
      "repository_name": "hwofficial/vault",
      "size": 38937129,
      "tags": [
        {
          "artifact_id": 242,
          "id": 294,
          "name": "1.0.3",
          "pull_time": "2025-08-19T09:29:05.492Z",
          "push_time": "2025-07-23T08:27:47.489Z",
          "repository_id": 37
        }
      ],
      "type": "IMAGE"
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
