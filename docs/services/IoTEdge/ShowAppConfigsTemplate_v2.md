# ShowAppConfigsTemplate

查询应用配置模板详情

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/templates/apps/configs/{{tpl_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --tpl_id
    required    string    path    模板id，节点下唯一。
```

## 请求示例

```bash
hcloud IoTEdge ShowAppConfigsTemplate/v2 --cli-profile=profileName --project_id=value --tpl_id=value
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
