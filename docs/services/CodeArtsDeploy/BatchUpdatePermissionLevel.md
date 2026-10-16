# BatchUpdatePermissionLevel

批量配置应用下鉴权级别为项目级或实例级。

- 云服务：CodeArtsDeploy（CodeArtsDeploy）
- 接口版本：v2
- 请求方式：`PUT /v3/applications/permission-level`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --application_ids.[N]
    required    array<string>    body    应用id
  --permission_level
    required    string    body    应用鉴权级别，instance：实例级；project：项目级
  --project_id
    required    string    body    项目id
```

## 请求示例

1. 执行 `hcloud CodeArtsDeploy BatchUpdatePermissionLevel --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsDeploy BatchUpdatePermissionLevel --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "application_ids": [
      {}
    ],
    "permission_level": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CodeArtsDeploy BatchUpdatePermissionLevel --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    请求成功失败状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
