# CreateEnvironment

应用下创建环境。

- 云服务：CodeArtsDeploy（CodeArtsDeploy）
- 接口版本：v2
- 请求方式：`POST /v1/applications/{{application_id}}/environments`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --application_id
    required    string    path    应用id
  --deploy_type
    required    integer    body    部署类型：0表示主机, 1表示kubernetes
  --name
    required    string    body    环境名称
  --os
    required    string    body    操作系统：windows|linux，需要和主机集群保持一致
  --project_id
    required    string    body    项目id
  --description
    optional    string    body    环境描述
```

## 请求示例

1. 执行 `hcloud CodeArtsDeploy CreateEnvironment --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsDeploy CreateEnvironment --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "deploy_type": 1,
    "description": "value",
    "name": "value",
    "os": "value",
    "project_id": "value"
  },
  "path": {
    "application_id": "value"
  }
}
```

```bash
hcloud CodeArtsDeploy CreateEnvironment --cli-profile=profileName --cli-jsonInput=request.json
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
  "id": "140ca97e701d4c4c93c5932d5bdb32ec",
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
