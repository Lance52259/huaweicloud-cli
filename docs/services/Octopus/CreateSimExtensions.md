# CreateSimExtensions

此接口用于创建扩展文件。接口基于地图文件的sha256判断扩展文件是否已存在，如果扩展文件不存在，响应中提供预签链接用于上传文件。

- 云服务：Octopus（Octopus）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/sim/pm/extensions`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --created_at
    required    number    body    创建时间。
  --file.created_at
    required    number    body    创建时间
  --file.expire
    required    integer    body    默认失效时间为600秒.
  --file.filename
    required    string    body    文件名
  --file.get_url
    required    string    body    GET地址
  --file.post
    required    object    body    POST地址
  --file.put_url
    required    string    body    PUT地址
  --file.ready
    required    boolean    body    文件状态
  --file.sha256
    required    string    body    文件sha256值
  --file.updated_at
    required    number    body    更新时间
  --file.url
    required    string    body    地址
  --id
    required    integer    body    扩展文件ID。
  --mount_path
    required    string    body    挂载路径
  --name
    required    string    body    名称
  --updated_at
    required    number    body    更新时间。
  --url
    required    string    body    扩展文件资源地址。
  --description
    optional    string    body    描述
  --file.post.fields.key
    optional    string    body    -
  --file.post.fields.policy
    optional    string    body    -
  --file.post.fields.x-amz-algorithm
    optional    string    body    -
  --file.post.fields.x-amz-credential
    optional    string    body    -
  --file.post.fields.x-amz-date
    optional    string    body    -
  --file.post.fields.x-amz-signature
    optional    string    body    -
  --file.post.url
    optional    string    body    POST地址
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Octopus CreateSimExtensions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Octopus CreateSimExtensions --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "created_at": 1,
    "description": "value",
    "file": {
      "created_at": 1,
      "expire": 1,
      "filename": "value",
      "get_url": "value",
      "post": {
        "fields": {
          "key": "value",
          "policy": "value",
          "x-amz-algorithm": "value",
          "x-amz-credential": "value",
          "x-amz-date": "value",
          "x-amz-signature": "value"
        },
        "url": "value"
      },
      "put_url": "value",
      "ready": true,
      "sha256": "value",
      "updated_at": 1,
      "url": "value"
    },
    "id": 1,
    "mount_path": "value",
    "name": "value",
    "updated_at": 1,
    "url": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Octopus CreateSimExtensions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  created_at
    number    创建时间。
  description
    string    描述
  file
    string    扩展文件信息。
  file.created_at
    number    创建时间
  file.expire
    integer    默认失效时间为600秒.
  file.filename
    string    文件名
  file.get_url
    string    GET地址
  file.post
    object    POST地址
  file.post.fields
    string    -
  file.post.fields.key
    string    -
  file.post.fields.policy
    string    -
  file.post.fields.x-amz-algorithm
    string    -
  file.post.fields.x-amz-credential
    string    -
  file.post.fields.x-amz-date
    string    -
  file.post.fields.x-amz-signature
    string    -
  file.post.url
    string    POST地址
  file.put_url
    string    PUT地址
  file.ready
    boolean    文件状态
  file.sha256
    string    文件sha256值
  file.updated_at
    number    更新时间
  file.url
    string    地址
  id
    integer    扩展文件ID。
  mount_path
    string    挂载路径
  name
    string    名称
  updated_at
    number    更新时间。
  url
    string    扩展文件资源地址。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "created_at": 0,
  "description": "string",
  "file": {
    "created_at": 0,
    "expire": 0,
    "filename": "string",
    "get_url": "string",
    "post": {
      "fields": {
        "key": "string",
        "policy": "string",
        "x-amz-algorithm": "string",
        "x-amz-credential": "string",
        "x-amz-date": "string",
        "x-amz-signature": "string"
      },
      "url": "string"
    },
    "put_url": "string",
    "ready": true,
    "sha256": "string",
    "updated_at": 0,
    "url": "string"
  },
  "id": 0,
  "mount_path": "string",
  "name": "string",
  "updated_at": 0,
  "url": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
