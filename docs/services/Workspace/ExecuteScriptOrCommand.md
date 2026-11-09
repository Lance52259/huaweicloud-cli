# ExecuteScriptOrCommand

批量执行脚本或命令。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/script-executions`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace ExecuteScriptOrCommand --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ExecuteScriptOrCommand --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "command": "string",
    "command_type": "string",
    "execution_timeout": 0,
    "gray_count": 0,
    "gray_fail_threshold": 0,
    "gray_resource_ids": [
      {}
    ],
    "resource_ids": [
      {}
    ],
    "resource_type": "string",
    "script_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace ExecuteScriptOrCommand --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
