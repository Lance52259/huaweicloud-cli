# ExecuteDesktopPoolScript

桌面池批量执行脚本。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/desktop-pools/{{pool_id}}/script-executions`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace ExecuteDesktopPoolScript --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ExecuteDesktopPoolScript --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "command_content": "string",
    "command_type": "POWERSHELL",
    "desktop_ids": [
      {}
    ],
    "execution_timeout": 0,
    "gray_count": 0,
    "gray_desktop_ids": [
      {}
    ],
    "gray_fail_threshold": 0,
    "post_finish": "string",
    "pre_start": "string",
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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace ExecuteDesktopPoolScript --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
