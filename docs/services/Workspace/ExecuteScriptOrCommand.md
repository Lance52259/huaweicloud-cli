# ExecuteScriptOrCommand

批量执行脚本或命令。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/script-executions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --command
    optional    string    body    执行的命令行，与script_ids二选一。
  --command_type
    optional    string    body    命令行的类型（POWERSHELL，BAT，SHELL）。
  --execution_timeout
    optional    integer    body    执行脚本的超时时间，单位分钟。
  --gray_count
    optional    integer    body    灰度资源数量。
  --gray_fail_threshold
    optional    integer    body    灰度失败阈值，达到阈值后停止进行下一批资源执行脚本，小于gray_count。
  --gray_resource_ids.[N]
    optional    array<string>    body    资源ID。
  --resource_ids.[N]
    optional    array<string>    body    资源ID。
  --resource_type
    optional    string    body    资源类型，如桌面(DESKTOP)。
  --script_ids.[N]
    optional    array<string>    body    脚本ID。
```

## 请求示例

1. 执行 `hcloud Workspace ExecuteScriptOrCommand --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ExecuteScriptOrCommand --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "command": "value",
    "command_type": "value",
    "execution_timeout": 1,
    "gray_count": 1,
    "gray_fail_threshold": 1,
    "gray_resource_ids": [
      {}
    ],
    "resource_ids": [
      {}
    ],
    "resource_type": "value",
    "script_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace ExecuteScriptOrCommand --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    执行脚本的任务ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_id": "0000000059071dbc01591661d3990019"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
