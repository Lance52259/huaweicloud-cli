# ModifyApplicationModule

修改应用模块。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`PUT /rest/application/v3.0/applications/{{application_id}}/modules/{{id}}`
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
  --name
    required    string    body    名称，只能由英文字母、中文、数字、中划线、下划线、小数点、空格组成，且不能以空格开头结尾，长度范围为1~64个字符。
  --category
    optional    string    body    类别，长度范围为0~64个字符。
  --description
    optional    string    body    描述，不能包含“>”和“<”字符，长度范围为0~256个字符。
  --in_charger
    optional    string    body    负责人，不能包含“>”和“<”字符，长度范围为0~64个字符。
  --in_charger_email
    optional    string    body    负责人邮箱，长度范围为0~64个字符。
  --in_charger_phone
    optional    string    body    负责人电话，区号长度范围为0~10个字符，号码长度范围为0~32个字符，区号和号码可以同时为空（也可以为-）或同时不为空，但不能一个不为空、另一个为空。
  --os_user
    optional    string    body    系统账号，用于进程管理。
  --process_restart_command
    optional    string    body    进程重启命令
  --process_start_command
    optional    string    body    进程启动命令。
  --process_status_collect_script
    optional    string    body    进程运行状态采集脚本内容。
  --process_status_collect_script_id
    optional    string    body    进程运行状态采集脚本id。
  --process_status_collect_script_params.[N].description
    optional    string    body    参数描述。
  --process_status_collect_script_params.[N].display_name
    optional    string    body    参数显示名称。
  --process_status_collect_script_params.[N].is_sensitive
    optional    integer    body    是否敏感。0：否，1：是。
  --process_status_collect_script_params.[N].param_name
    optional    string    body    参数名称。
  --process_status_collect_script_params.[N].param_value
    optional    string    body    参数值。
  --process_status_collect_script_version
    optional    string    body    进程运行状态采集脚本版本。
  --process_stop_command
    optional    string    body    进程停止命令。
  --script_type
    optional    string    body    脚本类型。
  --server_ids.[N]
    optional    array<string>    body    模块下的云服务器ID列表（是云服务器在CMDB的resId）。
  --version
    optional    string    body    应用模块版本。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ModifyApplicationModule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ModifyApplicationModule --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "category": "value",
    "description": "value",
    "in_charger": "value",
    "in_charger_email": "value",
    "in_charger_phone": "value",
    "name": "value",
    "os_user": "value",
    "process_restart_command": "value",
    "process_start_command": "value",
    "process_status_collect_script": "value",
    "process_status_collect_script_id": "value",
    "process_status_collect_script_params": [
      {
        "description": "value",
        "display_name": "value",
        "is_sensitive": 1,
        "param_name": "value",
        "param_value": "value"
      }
    ],
    "process_status_collect_script_version": "value",
    "process_stop_command": "value",
    "script_type": "value",
    "server_ids": [
      {}
    ],
    "version": "value"
  },
  "path": {
    "application_id": "value",
    "id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ModifyApplicationModule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务暂无内置错误码数据。
