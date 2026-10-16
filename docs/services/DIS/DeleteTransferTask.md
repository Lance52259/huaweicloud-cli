# DeleteTransferTask

该接口用于删除转储任务。

- 云服务：DIS（DIS）
- 接口版本：v2
- 请求方式：`DELETE /v2/{{project_id}}/streams/{{stream_name}}/transfer-tasks/{{task_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --stream_name
    required    string    path    已创建的通道的名称。
  --task_name
    required    string    path    待删除的转储任务名称。
```

## 请求示例

```bash
hcloud DIS DeleteTransferTask --cli-profile=profileName --project_id=value --stream_name=value --task_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
