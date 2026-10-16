# DeleteDesktopVolumes

删除桌面数据盘，删除后无法恢复。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/desktops/{{desktop_id}}/volumes/batch-delete`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --desktop_id
    required    string    path    桌面ID。
  --volume_ids.[N]
    optional    array<string>    body    待删除的桌面数据盘ID列表。
```

## 请求示例

1. 执行 `hcloud Workspace DeleteDesktopVolumes --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace DeleteDesktopVolumes --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "volume_ids": [
      {}
    ]
  },
  "path": {
    "desktop_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace DeleteDesktopVolumes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    任务ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "abc85365-0b2e-4b4f-a091-f7db72072d4b"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
