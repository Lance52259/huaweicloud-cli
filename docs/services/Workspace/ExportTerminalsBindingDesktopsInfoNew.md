# ExportTerminalsBindingDesktopsInfoNew

导出终端与桌面绑定配置excel。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v3/{{project_id}}/terminals/binding-desktops/template/export`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --language
    required    string    query    语言。
    
    - zh_CN：中文
    - en_US：英文
  --computer_name
    optional    string    query    桌面名。
  --mac
    optional    string    query    mac地址。
```

## 请求示例

```bash
hcloud Workspace ExportTerminalsBindingDesktopsInfoNew --cli-profile=profileName --project_id=value --language=value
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
  "task_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
