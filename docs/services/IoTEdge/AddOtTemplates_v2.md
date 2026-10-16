# AddOtTemplates

添加数采模板

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/templates/ots/data-sources`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --datasource_meta
    required    object    body    数据源元数据
  --description
    required    string    body    描述
  --name
    required    string    body    模板名称，允许中、数字、英文大小写、下划线、中划线
  --point_meta
    required    object    body    点位表元数据
  --tpl_id
    required    string    body    模板id
```

## 请求示例

1. 执行 `hcloud IoTEdge AddOtTemplates/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTEdge AddOtTemplates/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "datasource_meta": "value",
    "description": "value",
    "name": "value",
    "point_meta": "value",
    "tpl_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud IoTEdge AddOtTemplates/v2 --cli-profile=profileName --cli-jsonInput=request.json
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
  datasource_meta
    object    数据源元数据
  point_meta
    object    点位表元数据
  create_time
    string    创建时间
  update_time
    string    最后一次修改时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "datasource_meta": {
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
      "drivername": "OPCUA"
    }
  },
  "description": "通用opcua模板",
  "name": "sys_general_opcua",
  "point_meta": {
    "config_items": [
      {
        "description": "采集点位的地址",
        "example": "ns=2;s=Root/Motor/Voltage",
        "key": "address",
        "name": "点位地址"
      },
      {
        "description": "点位地址存储值的数据类型",
        "key": "data_type",
        "name": "点位值的数据类型"
      },
      {
        "description": "点位采集周期",
        "key": "cycle",
        "name": "点位采集周期"
      }
    ]
  },
  "tpl_id": "sys_general_opcua"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
