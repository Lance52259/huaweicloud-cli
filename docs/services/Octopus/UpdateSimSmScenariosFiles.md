# UpdateSimSmScenariosFiles

修改场景文件.

- 云服务：Octopus（Octopus）
- 接口版本：v2
- 请求方式：`PATCH /v2/{{project_id}}/sim/sm/scenarios/{{parent_lookup_id}}/files/{{sha256}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --parent_lookup_id
    required    string    path    场景ID
  --sha256
    required    string    path    文件sha256值
  --filename
    optional    string    body    文件名
  --ready
    optional    boolean    body    文件状态
```

## 请求示例

1. 执行 `hcloud Octopus UpdateSimSmScenariosFiles --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Octopus UpdateSimSmScenariosFiles --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "filename": "value",
    "ready": true
  },
  "path": {
    "parent_lookup_id": "value",
    "project_id": "value",
    "sha256": "value"
  }
}
```

```bash
hcloud Octopus UpdateSimSmScenariosFiles --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  bucket
    string    桶
  created_at
    number    创建时间
  expire
    integer    默认失效时间为600秒.
  filename
    string    文件名
  get_url
    string    GET地址
  path
    string    路径
  post
    object    POST地址
  post.fields
    string    -
  post.fields.key
    string    -
  post.fields.policy
    string    -
  post.fields.x-amz-algorithm
    string    -
  post.fields.x-amz-credential
    string    -
  post.fields.x-amz-date
    string    -
  post.fields.x-amz-signature
    string    -
  post.url
    string    POST地址
  put_url
    string    PUT地址
  ready
    boolean    状态
  sha256
    string    文件sha256值
  updated_at
    number    更新时间
  url
    string    地址
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "bucket": "string",
  "created_at": 0,
  "expire": 0,
  "filename": "string",
  "get_url": "string",
  "path": "string",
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
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
