# BatchDeleteWorkspaces

删除工作空间

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/{{instance_id}}/workspaces/batch-delete`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    DataArts Studio实例ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
  --workspace_ids.[N]
    required    array<string>    body    待删除的工作空间ID列表，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
```

## 请求示例

1. 执行 `hcloud DataArtsStudio BatchDeleteWorkspaces --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio BatchDeleteWorkspaces --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "workspace_ids": [
      {}
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio BatchDeleteWorkspaces --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  message
    string    返回消息
  is_success
    boolean    是否成功
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_success": true,
  "message": null
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
