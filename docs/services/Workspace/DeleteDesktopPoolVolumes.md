# DeleteDesktopPoolVolumes

桌面池批量删除磁盘。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/desktop-pools/{{pool_id}}/volumes/batch-delete`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --pool_id
    required    string    path    桌面池ID。
  --desktop_ids.[N]
    optional    array<string>    body    桌面id
  --handle_type
    optional    string    body    处理类型
    - ONLY_FOR_EXPAND：仅对新扩容桌面生效
    - FOR_EXPAND_AND_IDLE：对新扩容桌面与空闲桌面生效
    - FOR_EXPAND_AND_ALL：对新扩容桌面与已有全部桌面生效
  --volumes.[N].id
    optional    string    body    批量操作磁盘的磁盘集合id。
```

## 请求示例

1. 执行 `hcloud Workspace DeleteDesktopPoolVolumes --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace DeleteDesktopPoolVolumes --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "desktop_ids": [
      {}
    ],
    "handle_type": "value",
    "volumes": [
      {
        "id": "value"
      }
    ]
  },
  "path": {
    "pool_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace DeleteDesktopPoolVolumes --cli-profile=profileName --cli-jsonInput=request.json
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
