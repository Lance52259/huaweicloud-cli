# ClearJobRun

删除端点下所有的job运行记录。主要在删除指定端点下所有的Ray job/python job/spark job等job场景使用；输入参数workspace_id和endpoint_id；输出为接口运行成功或失败的响应消息，无具体的返回值内容。此接口为同步接口，无配套使用接口和特殊场景。

- 云服务：DataArtsFabricEp（DataArtsFabricEp）
- 接口版本：v1
- 请求方式：`DELETE /v1/workspaces/{{workspace_id}}/endpoints/{{endpoint_id}}/jobs/runs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --endpoint_id
    required    string    path    Endpoint的ID
  --workspace_id
    required    string    path    Workspace的ID
```

## 请求示例

```bash
hcloud DataArtsFabricEp ClearJobRun --cli-profile=profileName --endpoint_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务暂无内置错误码数据。
