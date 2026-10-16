# AddAppConfigsTemplates

添加应用配置模板

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/templates/apps/configs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --config_tabs
    required    object    body    配置项元数据
  --description
    required    string    body    描述
  --name
    required    string    body    模板名称，允许中、数字、英文大小写、下划线、中划线
  --tpl_id
    required    string    body    模板id
  --default_values
    optional    object    body    默认配置数据
```

## 请求示例

1. 执行 `hcloud IoTEdge AddAppConfigsTemplates/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTEdge AddAppConfigsTemplates/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "config_tabs": "value",
    "default_values": "value",
    "description": "value",
    "name": "value",
    "tpl_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud IoTEdge AddAppConfigsTemplates/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tpl_id
    string    模板id
  name
    string    模板名称
  description
    string    描述
  config_tabs
    object    配置项数据
  default_values
    object    默认数据
  create_time
    string    创建时间
  update_time
    string    最后一次修改时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "config_tabs": [
    {
      "config_items": [
        {
          "description": "服务完整URL",
          "example": "opc.tcp://127.0.0.1:53530/OPCUA",
          "key": "endpoint",
          "name": "服务端点"
        },
        {
          "description": "OPCUA服务器认证用户名",
          "example": "admin",
          "key": "username",
          "name": "用户名"
        },
        {
          "data_type": "string",
          "description": "OPCUA服务器认证密码",
          "key": "password",
          "name": "密码"
        }
      ],
      "description": "连接信息",
      "key": "connection_info",
      "name": "连接信息"
    },
    {
      "config_items": [
        {
          "description": "采集周期",
          "key": "default_cycle",
          "name": "采集周期"
        }
      ],
      "description": "连接附加参数",
      "key": "collection_paras",
      "name": "连接附加参数"
    }
  ],
  "default_values": {
    "appname": "LINK"
  },
  "description": "通用应用模板",
  "name": "general_app_tpl",
  "tpl_id": "general_app_tpl"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
