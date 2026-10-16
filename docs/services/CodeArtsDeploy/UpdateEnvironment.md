# UpdateEnvironment

应用下编辑环境。

- 云服务：CodeArtsDeploy（CodeArtsDeploy）
- 接口版本：v2
- 请求方式：`PUT /v1/applications/{{application_id}}/environments/{{environment_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --application_id
    required    string    path    应用id
  --environment_id
    required    string    path    环境id
  --description
    optional    string    body    环境描述信息
  --name
    optional    string    body    环境名称
```

## 请求示例

1. 执行 `hcloud CodeArtsDeploy UpdateEnvironment --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsDeploy UpdateEnvironment --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "name": "value"
  },
  "path": {
    "application_id": "value",
    "environment_id": "value"
  }
}
```

```bash
hcloud CodeArtsDeploy UpdateEnvironment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    请求成功失败状态
  id
    string    环境id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "54e5b8b0d10148cc96142ac9d6c1c1f6",
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
