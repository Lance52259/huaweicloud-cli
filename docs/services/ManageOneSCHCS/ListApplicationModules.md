# ListApplicationModules

查询应用模块列表，支持分页查询和条件过滤。


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/application/v3.0/applications/{{application_id}}/modules`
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
  --category
    optional    string    query    应用模块的类别。
  --id
    optional    string    query    应用模块ID，支持模糊查询。
  --limit
    optional    string    query    分页查询，每页查询数据条数的最大值，1~100 ，默认值：10。
  --name
    optional    string    query    应用模块的名称，支持模糊查询。
  --sort_key
    optional    string    query    排序参数，合法的取值：ecs_count（云服务器数量），create_time（创建时间），默认按照创建时间排序。
  --sort_order
    optional    string    query    排序顺序，合法的取值：desc（降序），asc（升序），默认按照降序排序。
  --start
    optional    string    query    分页查询的起始位置，默认值为0。
  --status
    optional    string    query    应用模块的状态（running，stoped，abnormal，unknown）。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListApplicationModules --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListApplicationModules --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "application_id": "value"
  },
  "query": {
    "category": "value",
    "id": "value",
    "limit": "value",
    "name": "value",
    "sort_key": "value",
    "sort_order": "value",
    "start": "value",
    "status": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListApplicationModules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "actual_total": 2,
  "application_modules": [
    {
      "app_id": "2058FBD491E734E1BE3416AEA655966A",
      "category": "",
      "create_time": "1587956000000",
      "description": "",
      "id": "71F92FBB82F33B3FB5E8E88751F38C5B",
      "in_charger": "",
      "in_charger_email": "",
      "in_charger_phone": "",
      "name": "66666666666666",
      "os_user": null,
      "process_restart_command": "",
      "process_start_command": "",
      "process_status_collect_script": "",
      "process_stop_command": "",
      "script_type": null,
      "server_list": [],
      "status": "unknown",
      "version": ""
    },
    {
      "app_id": "2058FBD491E734E1BE3416AEA655966A",
      "category": "",
      "create_time": "1587904861000",
      "description": "",
      "id": "95FB8B488A463EA984C6B3BCB0C84CA6",
      "in_charger": "",
      "in_charger_email": "",
      "in_charger_phone": "-",
      "name": "1111111111",
      "os_user": "nobody",
      "process_restart_command": "",
      "process_start_command": "",
      "process_status_collect_script": "",
      "process_stop_command": "",
      "script_type": "python",
      "server_list": [],
      "status": "unknown",
      "version": ""
    }
  ],
  "total": 2
}
```

## 常见错误码

该云服务暂无内置错误码数据。
