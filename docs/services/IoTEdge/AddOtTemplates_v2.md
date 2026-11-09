# AddOtTemplates

添加数采模板

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/templates/ots/data-sources`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud IoTEdge AddOtTemplates/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTEdge AddOtTemplates/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "datasource_meta": {
      "config_tabs": [
        {
          "config_items": [
            {
              "crypted": false,
              "data_type": "string",
              "description": "服务完整URL",
              "example": "opc.tcp://127.0.0.1:53530/OPCUA",
              "key": "endpoint",
              "max_length": 128,
              "name": "服务端点",
              "required": true
            },
            {
              "crypted": false,
              "data_type": "string",
              "description": "OPCUA服务器认证用户名",
              "example": "admin",
              "key": "username",
              "max_length": 128,
              "name": "用户名",
              "required": false
            },
            {
              "crypted": true,
              "data_type": "string",
              "description": "OPCUA服务器认证密码",
              "example": "******",
              "key": "password",
              "max_length": 512,
              "name": "密码",
              "required": false
            }
          ],
          "description": "连接信息",
          "key": "connection_info",
          "name": "连接信息"
        },
        {
          "config_items": [
            {
              "crypted": false,
              "data_type": "int",
              "description": "采集周期",
              "example": 10000,
              "key": "default_cycle",
              "max_length": 65535,
              "name": "采集周期",
              "required": true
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
          "crypted": false,
          "data_type": "string",
          "description": "采集点位的地址",
          "example": "ns=2;s=Root/Motor/Voltage",
          "key": "address",
          "max_length": 256,
          "name": "点位地址",
          "required": true
        },
        {
          "crypted": false,
          "data_type": "string",
          "description": "点位地址存储值的数据类型",
          "example": "int，decimal",
          "key": "data_type",
          "max_length": 128,
          "name": "点位值的数据类型",
          "required": true
        },
        {
          "crypted": false,
          "data_type": "int",
          "description": "点位采集周期",
          "example": 10000,
          "key": "cycle",
          "max_length": 65535,
          "name": "点位采集周期",
          "required": true
        }
      ]
    },
    "tpl_id": "sys_general_opcua"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IoTEdge AddOtTemplates/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
