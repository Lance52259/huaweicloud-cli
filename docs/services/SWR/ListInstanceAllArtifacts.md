# ListInstanceAllArtifacts

获取仓库实例的所有制品版本列表

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/artifacts`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    企业仓库实例ID
  --limit
    optional    integer    query    返回条数，默认为10，最大值为100。**注意：marker和limit参数需要配套使用。**
  --marker
    optional    integer    query    分页查询时的查询标记，使用上一次接口调用返回的next_marker值。默认值为1。**注意：marker和limit参数需要配套使用。**
```

## 请求示例

```bash
hcloud SWR ListInstanceAllArtifacts --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
  artifacts.[N].extra_attrs.{*}
    object    制品的一些额外属性，比如制品的构建时间(created)、支持的操作系统(os)、支持CPU架构(architecture)等信息。
  artifacts.[N].references.[N].parent_id
    integer    父制品的ID。
  artifacts.[N].references.[N].child_id
    integer    子制品的ID。
  artifacts.[N].references.[N].child_digest
    string    子制品的digest。
  artifacts.[N].references.[N].platform.architecture
    string    制品适用的CPU架构。
  artifacts.[N].references.[N].platform.os
    string    制品适用的操作系统。
  artifacts.[N].references.[N].platform.os.version
    string    制品适用的操作系统版本。
  artifacts.[N].references.[N].platform.os.features.[N]
    array<string>    制品适用的操作系统特性。
  artifacts.[N].references.[N].platform.variant
    string    同一系列 CPU 下的细分型号，例如 Intel i5-13400、i5-13600 属于同代不同 variant。
  next_marker
    integer    下一次分页查询的起始ID。如果未返回该值，则表示数据已查询完毕
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "artifacts": [
    {
      "digest": "sha256:3ee2a6bffb6dfec67be23fd0f6c0e8a48620277582e01800b4ad3c03ad0d9489",
      "id": 3804,
      "manifest_media_type": "application/vnd.docker.distribution.manifest.v2+json",
      "media_type": "application/vnd.docker.container.image.v1+json",
      "namespace_id": 87,
      "pull_time": "0001-01-01T00:00:00.000Z",
      "push_time": "2021-02-03T10:22:11.840Z",
      "repository_id": 402,
      "size": 8049952,
      "type": "IMAGE"
    }
  ],
  "next_marker": 10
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
