# CreateApplicationModule

创建应用模块。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/application/v3.0/applications/{{application_id}}/modules`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --x-language
    optional    string    header    语言信息。
  --application_id
    required    string    path    应用ID。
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

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS CreateApplicationModule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS CreateApplicationModule --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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
    "application_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS CreateApplicationModule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "module_id": "3F6F9F27A3273A9C952C71AAEAD52BAB"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
