# NovaResizeServer

变更单台云服务器规格。

对于运行中的弹性云服务器，系统会自动关机，并将弹性云服务器中的数据拷贝到目标节点（目标节点可与源节点相同）后重新启动弹性云服务器。

底层资源不足时，该接口会自动回滚。

该接口不单独使用，需要轮询判断虚拟机状态，当虚拟机同时满足"status"为"VERIFY_RESIZE"、"OS-EXT-STS:task_state"为""、"OS-EXT-STS:vm_state"为"RESIZED"时，配合“确认变更云服务器规格（POST /v2/{project_id}/servers/{server_id}/action）”或“回退变更云服务器规格（POST /v2/{project_id}/servers/{server_id}/action）”两个接口一起使用。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`POST 07 /v2.1/{{project_id}}/servers/{{server_id}}/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --server_id
    required    string    path    云服务器ID。
  --resize.flavorRef
    required    string    body    新规格ID
```

## 请求示例

```bash
hcloud ECS NovaResizeServer --cli-profile=profileName --project_id=value --server_id=value --resize.flavorRef=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
