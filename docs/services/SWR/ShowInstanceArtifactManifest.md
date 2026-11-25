# ShowInstanceArtifactManifest

获取制品的Manifest信息

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/namespaces/{{namespace_name}}/repositories/{{repository_name}}/artifacts/{{reference}}/manifest`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    注册表实例ID
  --namespace_name
    required    string    path    命名空间名称
  --reference
    required    string    path    制品摘要
  --repository_name
    required    string    path    制品仓库名称, 如果您的镜像名称repository_name参数中有/，请先把 / 替换成 %2F 再进行请求。注意：使用curl命令请求，需要把 / 替换成 %252F(即 %2F 的 % 被编码为 %25)再次请求。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SWR ShowInstanceArtifactManifest --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SWR ShowInstanceArtifactManifest --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "instance_id": "value",
    "namespace_name": "value",
    "project_id": "value",
    "reference": "value",
    "repository_name": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SWR ShowInstanceArtifactManifest --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "config": {
    "digest": "sha256:172acc6b1fe2930754a9f9d94703a7d571a1eb38cf54f93f47a5a47383baab20",
    "mediaType": "application/vnd.docker.container.image.v1+json",
    "size": 1216
  },
  "layers": [
    {
      "digest": "sha256:da9a91b252b0ddcdb64ac42b23b8c1ae6ef3f020987988ebc882d9ec98144df0",
      "mediaType": "application/vnd.docker.image.rootfs.diff.tar.gzip",
      "size": 96
    }
  ],
  "mediaType": "application/vnd.docker.distribution.manifest.v2+json",
  "schemaVersion": 2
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
