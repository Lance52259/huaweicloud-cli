# ShowInstanceArtifactAddition

获取制品附加信息

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/namespaces/{{namespace_name}}/repositories/{{repository_name}}/artifacts/{{reference}}/additions/{{addition}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --addition
    required    string    path    制品附加信息
  --instance_id
    required    string    path    企业仓库实例ID
  --namespace_name
    required    string    path    命名空间名称
  --reference
    required    string    path    制品摘要
  --repository_name
    required    string    path    仓库名称
```

## 请求示例

1. 执行 `hcloud SWR ShowInstanceArtifactAddition --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SWR ShowInstanceArtifactAddition --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "addition": "value",
    "instance_id": "value",
    "namespace_name": "value",
    "project_id": "value",
    "reference": "value",
    "repository_name": "value"
  }
}
```

```bash
hcloud SWR ShowInstanceArtifactAddition --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  build_histories.[N].created_at
    string    构建时间
  build_histories.[N].created_by
    string    构建命令
  build_histories.[N].empty_layer
    boolean    是否空层
  build_histories.[N].mediaType
    string    镜像层格式
  build_histories.[N].size
    integer    镜像层大小
  build_histories.[N].digest
    string    镜像层sha256信息
  total
    integer    构建历史条数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "build_histories": [
    {
      "created_by": "/bin/sh -c #(nop) ADD file:aa56bc8f2fea9c0c81ca085bfa273ad1a3b0d46f51b8c9c61b483340c902024f in / ",
      "digest": "sha256:a5b4cfae24aaa36d4b7f3c9ee3b096c91dbc0a9290b383f5146225f8a5ee0b83",
      "empty_layer": false,
      "mediaType": "application/vnd.docker.image.rootfs.diff.tar.gzip",
      "size": 699243
    }
  ],
  "total": 2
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
