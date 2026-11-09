# UpdateDeviceShadowDesiredData

应用服务器可调用此接口配置设备影子的预期属性（desired区），当设备上线或者设备上报属性时把属性下发给设备。

设备影子介绍：
设备影子是一个用于存储和检索设备当前状态信息的JSON文档。
- 每个设备有且只有一个设备影子，由设备ID唯一标识
- 设备影子用于存储设备上报的(状态)属性和应用程序期望的设备(状态)属性
- 无论该设备是否在线，都可以通过该影子获取和设置设备的属性
- 设备上线或者设备上报属性时，如果desired区和reported区存在差异，则将差异部分下发给设备，配置的预期属性需在产品模型中定义且method具有可写属性“W”才可下发
- 该接口仅支持配置单个设备的设备影子的预期数据，如需多个设备的设备影子配置，请参见 [[创建批量任务](https://support.huaweicloud.com/api-iothub/iot_06_v5_0045.html)](tag:hws)[[创建批量任务](https://support.huaweicloud.com/intl/zh-cn/api-iothub/iot_06_v5_0045.html)](tag:hws_hk)。

限制：
设备影子JSON文档中的key不允许特殊字符：点(.)、dollar符号($)、空char(十六进制的ASCII码为00)。如果包含了以上特殊字符则无法正常刷新影子文档。

- 云服务：IoTDA（IoTDA）
- 接口版本：v5
- 请求方式：`PUT /v5/iot/{{project_id}}/devices/{{device_id}}/shadow`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Instance-Id
    optional    string    header    **参数说明**：实例ID。物理多租下各实例的唯一标识，一般华为云租户无需携带该参数，仅在物理多租场景下从管理面访问API时需要携带该参数。您可以在IoTDA管理控制台界面，选择左侧导航栏“总览”页签查看当前实例的ID。
  --device_id
    required    string    path    **参数说明**：设备ID，用于唯一标识一个设备。在注册设备时直接指定，或者由物联网平台分配获得。由物联网平台分配时，生成规则为"product_id" + "_" + "node_id"拼接而成。
    **取值范围**：长度不超过128，只允许字母、数字、下划线（_）、连接符（-）的组合。
  --shadow.[N].desired
    optional    object    body    **参数说明**：设备影子期望属性数据，Json格式，里面是一个个键值对，每个键都是产品模型中属性的参数名(property_name)，目前如样例所示只支持一层结构；如果想要删除整个desired可以填写空Object(例如"desired":{})，如果想要删除某一个属性期望值可以将属性置位null(例如{"temperature":null})
  --shadow.[N].service_id
    optional    string    body    **参数说明**：设备的服务ID，在设备关联的产品模型中定义。
  --shadow.[N].version
    optional    integer    body    **参数说明**：设备影子的版本，携带该参数时平台会校验值必须等于当前影子版本，初始从0开始。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IoTDA UpdateDeviceShadowDesiredData --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTDA UpdateDeviceShadowDesiredData --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "shadow": [
      {
        "desired": {
          "temperature": "60"
        },
        "service_id": "WaterMeter",
        "version": 1
      }
    ]
  },
  "path": {
    "device_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IoTDA UpdateDeviceShadowDesiredData --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  device_id
    string    设备ID，用于唯一标识一个设备。在注册设备时直接指定，或者由物联网平台分配获得。由物联网平台分配时，生成规则为"product_id" + "_" + "node_id"拼接而成。
  shadow.[N].service_id
    string    设备的服务ID，在设备关联的产品模型中定义。
  shadow.[N].desired.properties
    object    设备影子的属性数据，Json格式，里面是一个个键值对，每个键都是产品模型中属性的参数名(property_name)，目前如样例所示只支持一层结构。
    **注意**：JSON结构的key当前不支持特殊字符：点(.)、dollar符号($)、空char(十六进制的ASCII码为00),key为以上特殊字符无法正常刷新设备影子
  shadow.[N].desired.event_time
    string    事件操作时间，格式：yyyyMMdd'T'HHmmss'Z'，如20151212T121212Z。
  shadow.[N].reported.properties
    object    设备影子的属性数据，Json格式，里面是一个个键值对，每个键都是产品模型中属性的参数名(property_name)，目前如样例所示只支持一层结构。
    **注意**：JSON结构的key当前不支持特殊字符：点(.)、dollar符号($)、空char(十六进制的ASCII码为00),key为以上特殊字符无法正常刷新设备影子
  shadow.[N].reported.event_time
    string    事件操作时间，格式：yyyyMMdd'T'HHmmss'Z'，如20151212T121212Z。
  shadow.[N].version
    integer    设备影子的版本，携带该参数时平台会校验值必须等于当前影子版本，初始从0开始。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "device_id": "40fe3542-f4cc-4b6a-98c3-61a49ba1acd4",
  "shadow": [
    {
      "desired": {
        "event_time": "20151212T121212Z",
        "properties": {
          "temperature": "60"
        }
      },
      "reported": {
        "event_time": "20151212T121212Z",
        "properties": {
          "temperature": "60"
        }
      },
      "service_id": "WaterMeter",
      "version": 2
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
