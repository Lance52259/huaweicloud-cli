# CreateSimSmMaps

创建场景地图.

- 云服务：Octopus（Octopus）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/sim/sm/maps`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --agreement_confirm
    required    boolean    body    是否同意协议，必须为true
  --file
    required    string    body    文件
  --file.filename
    required    string    body    文件名
  --file.sha256
    required    string    body    文件sha256值
  --version
    required    string    body    版本
  --version
    required    string    body    * `v1.4.0` - v1.4.0
    * `v1.5.0` - v1.5.0
    * `v1.6.0` - v1.6.0
    * `v1.6.1` - v1.6.1
    * `v1.7.0` - v1.7.0
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Octopus CreateSimSmMaps --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Octopus CreateSimSmMaps --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "agreement_confirm": true,
    "file": {
      "filename": "string",
      "sha256": "string"
    },
    "version": {}
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Octopus CreateSimSmMaps --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  url
    string    地址
  id
    integer    ID
  created_at
    number    创建时间
  updated_at
    number    更新时间
  file
    string    文件
  file.url
    string    地址
  file.sha256
    string    文件sha256值
  file.created_at
    number    创建时间
  file.updated_at
    number    更新时间
  file.post.url
    string    POST地址
  file.post.fields.key
    string    -
  file.post.fields.x-amz-algorithm
    string    -
  file.post.fields.x-amz-credential
    string    -
  file.post.fields.x-amz-date
    string    -
  file.post.fields.policy
    string    -
  file.post.fields.x-amz-signature
    string    -
  file.put_url
    string    PUT地址
  file.get_url
    string    GET地址
  file.expire
    integer    默认失效时间为600秒.
  file.ready
    boolean    文件状态
  file.filename
    string    文件名
  version
    string    版本
  version
    string    * `v1.4.0` - v1.4.0
    * `v1.5.0` - v1.5.0
    * `v1.6.0` - v1.6.0
    * `v1.6.1` - v1.6.1
    * `v1.7.0` - v1.7.0
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "created_at": 0,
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
  "updated_at": 0,
  "url": "string",
  "version": {}
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
