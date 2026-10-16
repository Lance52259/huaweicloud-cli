# ShowApplicationModule

查询应用模块详情。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/application/v3.0/applications/{{application_id}}/modules/{{id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-language
    optional    string    header    语言信息。
  --application_id
    required    string    path    应用ID。
  --id
    required    string    path    应用模块ID。
```

## 请求示例

```bash
hcloud ManageOneSCHCS ShowApplicationModule --cli-profile=profileName --application_id=value --id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "app_id": "2058FBD491E734E1BE3416AEA655966A",
  "create_time": "1587989304000",
  "description": "",
  "id": "772B968994C83542821462FD90215431",
  "in_charger": "",
  "in_charger_email": "",
  "in_charger_phone": "-",
  "name": "ddddd",
  "os_user": "nobody",
  "process_restart_command": "",
  "process_start_command": "",
  "process_status_collect_script": "",
  "process_status_collect_script_id": "",
  "process_status_collect_script_params": [
    {
      "description": "xxx",
      "display_name": "xxx",
      "is_sensitive": 0,
      "param_name": "xxx",
      "param_value": "xxx"
    },
    {
      "description": "xxx",
      "display_name": "xxx",
      "is_sensitive": 0,
      "param_name": "xxx",
      "param_value": "xxx"
    }
  ],
  "process_stop_command": "",
  "script_type": "python",
  "server_list": [],
  "status": "unknown",
  "version": ""
}
```

## 常见错误码

该云服务暂无内置错误码数据。
