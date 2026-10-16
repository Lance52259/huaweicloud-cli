# ExecuteDesktopPoolScript

桌面池批量执行脚本。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/desktop-pools/{{pool_id}}/script-executions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --pool_id
    required    string    path    桌面池ID。
  --command_content
    optional    string    body    执行的命令行，与script_ids二选一。
  --command_type
    optional    string    body    命令行类型，执行命令行时必传。
    - POWERSHELL：WINDOWS系统使用。
    - BAT：WINDOWS系统使用。
    - SHELL：LINUX系统使用。
  --desktop_ids.[N]
    optional    array<string>    body    桌面id。
  --execution_timeout
    optional    integer    body    执行脚本的超时时间，单位分钟，默认1分钟。
  --gray_count
    optional    integer    body    首批执行的桌面数量，优先级高于gray_desktop_ids。
  --gray_desktop_ids.[N]
    optional    array<string>    body    桌面id。
  --gray_fail_threshold
    optional    integer    body    灰度失败阈值，灰度执行失败次数达到该值时，不执行下一批任务。
  --post_finish
    optional    string    body    执行脚本完成后置步骤，当前支持关机（stop）、重启（reboot）。
  --pre_start
    optional    string    body    执行脚本前置步骤。
  --script_ids.[N]
    optional    array<string>    body    脚本id。
```

## 请求示例

1. 执行 `hcloud Workspace ExecuteDesktopPoolScript --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ExecuteDesktopPoolScript --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "command_content": "value",
    "command_type": "value",
    "desktop_ids": [
      {}
    ],
    "execution_timeout": 1,
    "gray_count": 1,
    "gray_desktop_ids": [
      {}
    ],
    "gray_fail_threshold": 1,
    "post_finish": "value",
    "pre_start": "value",
    "script_ids": [
      {}
    ]
  },
  "path": {
    "pool_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace ExecuteDesktopPoolScript --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    任务id。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_id": "00298bb0-104a-4467-9b15-876c6fb7a99f"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
