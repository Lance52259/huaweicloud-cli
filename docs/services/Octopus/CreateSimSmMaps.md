# CreateSimSmMaps

创建场景地图.

- 云服务：Octopus（Octopus）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/sim/sm/maps`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --agreement_confirm
    required    boolean    body    是否同意协议，必须为true
  --file.filename
    required    string    body    文件名
  --file.sha256
    required    string    body    文件sha256值
  --version
    required    string    body    版本
```

## 请求示例

1. 执行 `hcloud Octopus CreateSimSmMaps --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Octopus CreateSimSmMaps --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "agreement_confirm": true,
    "file": {
      "filename": "value",
      "sha256": "value"
    },
    "version": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Octopus CreateSimSmMaps --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  created_at
    number    创建时间
  file
    string    文件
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
    integer    ID
  updated_at
    number    更新时间
  url
    string    地址
  version
    string    版本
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
  "version": "v1.4.0"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
