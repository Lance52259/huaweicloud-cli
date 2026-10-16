# AttachImageServerApp

分发应用软件信息至镜像实例，管理员可以按需下载并安装应用软件。
* 目前只支持来自云应用仓库的软件信息。
* 只允许对状态为 `实例正常运行`、`镜像任务结束` 的实例分发软件信息。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/image-servers/{{server_id}}/actions/attach-app`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --server_id
    required    string    path    镜像实例唯一标识。
  --items.[N]
    required    array<string>    body    云应用仓库软件唯一标识。
```

## 请求示例

1. 执行 `hcloud WorkspaceApp AttachImageServerApp --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp AttachImageServerApp --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "items": [
      {}
    ]
  },
  "path": {
    "project_id": "value",
    "server_id": "value"
  }
}
```

```bash
hcloud WorkspaceApp AttachImageServerApp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  uri
    string    分发软件信息的URI。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "uri": "输入长度 = 4154输出长度 = 3111CertUtil: -decode 命令成功完成。C:\\Windows\\system32\u003ecurl -s \"http://wks-app-26a0420e9e2845********RK4SWHHL\u0026"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
