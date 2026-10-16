# BatchRunDesktops

批量操作桌面，用于批量开机、关机、休眠和重启。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/desktops/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --desktop_ids.[N]
    required    array<string>    body    操作的桌面ID列表。
  --op_type
    required    string    body    操作类型。
    - os-start 启动。
    - reboot 重启。
    - os-stop 关机。
    - os-hibernate 休眠。
  --type
    optional    string    body    SOFT：普通操作；HARD：强制操作。例如type为HARD，op_type为os-stop代表强制关机。
```

## 请求示例

1. 执行 `hcloud Workspace BatchRunDesktops --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace BatchRunDesktops --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "desktop_ids": [
      {}
    ],
    "op_type": "value",
    "type": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace BatchRunDesktops --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    API响应基类，用于老接口200响应，对文档不呈现。
  failed_operation_list.[N].desktop_id
    string    桌面ID。
  failed_operation_list.[N].desktop_name
    string    桌面名称。
  failed_operation_list.[N].error_code
    string    操作失败的错误码。
  failed_operation_list.[N].error_msg
    string    操作失败的原因描述。
  job_id
    string    任务ID，冷迁移启动时返回。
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
