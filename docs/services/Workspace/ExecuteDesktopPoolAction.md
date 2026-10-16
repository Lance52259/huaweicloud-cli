# ExecuteDesktopPoolAction

操作桌面池，用于桌面池里面的桌面批量开机、关机、重启和休眠。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/desktop-pools/{{pool_id}}/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --pool_id
    required    string    path    桌面池ID。
  --op_type
    required    string    body    操作类型。
    -os-start 开机。
    -os-stop 关机。
    -reboot 重启。
    -hibernate 休眠。
  --type
    optional    string    body    执行类型。例如type为HARD，op_type为os-stop代表强制关机。
    - SOFT：普通操作。
    - HARD：强制操作。
```

## 请求示例

```bash
hcloud Workspace ExecuteDesktopPoolAction --cli-profile=profileName --project_id=value --pool_id=value --op_type=value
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
