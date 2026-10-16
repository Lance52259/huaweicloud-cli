# ListRoutingRules

应用服务器可调用此接口查询物联网平台中设置的规则条件列表。

- 云服务：IoTDA（IoTDA）
- 接口版本：v5
- 请求方式：`GET /v5/iot/{{project_id}}/routing-rule/rules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Instance-Id
    optional    string    header    **参数说明**：实例ID。物理多租下各实例的唯一标识，一般华为云租户无需携带该参数，仅在物理多租场景下从管理面访问API时需要携带该参数。您可以在IoTDA管理控制台界面，选择左侧导航栏“总览”页签查看当前实例的ID。
  --active
    optional    boolean    query    **参数说明**：规则条件的状态是否为激活。
  --app_id
    optional    string    query    **参数说明**：资源空间ID。此参数为非必选参数，携带app_id查询指定资源空间下的规则动作列表，不携带app_id则查询[[默认资源空间](https://support.huaweicloud.com/usermanual-iothub/iot_01_0006.html#section0)](tag:hws)[[默认资源空间](https://support.huaweicloud.com/intl/zh-cn/usermanual-iothub/iot_01_0006.html#section0)](tag:hws_hk)下的规则动作列表。
    **取值范围**：长度不超过36，只允许字母、数字、下划线（_）、连接符（-）的组合。
  --app_type
    optional    string    query    **参数说明**：租户规则的生效范围。
    **取值范围**：
    - GLOBAL：生效范围为租户级。
    - APP：生效范围为资源空间级。如果类型为APP，可携带app_id查询指定资源空间下的规则动作列表，不携带app_id则查询[[默认资源空间](https://support.huaweicloud.com/usermanual-iothub/iot_01_0006.html#section0)](tag:hws)[[默认资源空间](https://support.huaweicloud.com/intl/zh-cn/usermanual-iothub/iot_01_0006.html#section0)](tag:hws_hk)下的规则列表。
  --event
    optional    string    query    **参数说明**：订阅的资源事件。
    **取值范围**：与资源有关，不同的资源，事件不同。 event需要与resource关联使用，具体的“resource：event”映射关系如下：
    - device：create（设备添加）
    - device：delete（设备删除）
    - device：update（设备更新）
    - device.status：update （设备状态变更）
    - device.property：report（设备属性上报）
    - device.message：report（设备消息上报）
    - device.message.status：update（设备消息状态变更）
    - batchtask：update （批量任务状态变更）
    - product：create（产品添加）
    - product：delete（产品删除）
    - product：update（产品更新）
    - device.command.status：update（设备异步命令状态更新）。
  --limit
    optional    integer    query    **参数说明**：分页查询时每页显示的记录数。默认每页10条记录，最大设定每页50条记录。
    **取值范围**：1-50的整数，默认值为10。
  --marker
    optional    string    query    **参数说明**：上一次分页查询结果中最后一条记录的ID，在上一次分页查询时由物联网平台返回获得。分页查询时物联网平台是按marker也就是记录ID降序查询的，越新的数据记录ID也会越大。若填写marker，则本次只查询记录ID小于marker的数据记录。若不填写，则从记录ID最大也就是最新的一条数据开始查询。如果需要依次查询所有数据，则每次查询时必须填写上一次查询响应中的marker值。
    **取值范围**：长度为24的十六进制字符串，默认值为ffffffffffffffffffffffff。
  --offset
    optional    integer    query    **参数说明**：表示从marker后偏移offset条记录开始查询。默认为0，取值范围为0-500的整数。当offset为0时，表示从marker后第一条记录开始输出。 - 限制offset最大值是出于API性能考虑，您可以搭配marker使用该参数实现翻页，例如每页50条记录，1-11页内都可以直接使用offset跳转到指定页，但到11页后，由于offset限制为500，您需要使用第11页返回的marker作为下次查询的marker，以实现翻页到12-22页。
    **取值范围**：0-500的整数，默认为0。
  --resource
    optional    string    query    **参数说明**：订阅的资源名称。
    **取值范围**：
    - device：设备。
    - device.property：设备属性。
    - device.message：设备消息。
    - device.message.status：设备消息状态。
    - device.status：设备状态。
    - batchtask：批量任务。
    - product：产品。
    - device.command.status：设备异步命令状态。
  --rule_name
    optional    string    query    **参数说明**：用户自定义的规则名称
```

## 请求示例

1. 执行 `hcloud IoTDA ListRoutingRules --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTDA ListRoutingRules --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "active": true,
    "app_id": "value",
    "app_type": "value",
    "event": "value",
    "limit": 1,
    "marker": "value",
    "offset": 1,
    "resource": "value",
    "rule_name": "value"
  }
}
```

```bash
hcloud IoTDA ListRoutingRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  rules.[N].rule_id
    string    规则触发条件ID，用于唯一标识一个规则触发条件，在创建规则条件时由物联网平台分配获得。
  rules.[N].rule_name
    string    用户自定义的规则名称。
  rules.[N].description
    string    用户自定义的规则描述。
  rules.[N].subject.resource
    string    **参数说明**：资源名称。
    **取值范围**：
    - device：设备。
    - device.property：设备属性。
    - device.message：设备消息。
    - device.message.status：设备消息状态。
    - device.status：设备状态。
    - batchtask：批量任务。
    - product：产品。
    - device.command.status：设备异步命令状态。
  rules.[N].subject.event
    string    **参数说明**：资源事件。
    **取值范围**：与资源有关，不同的资源，事件不同。event需要与resource关联使用，具体的“resource：event”映射关系如下：
    - device：create（设备添加）
    - device：delete（设备删除）
    - device：update（设备更新）
    - device.status：update （设备状态变更）
    - device.property：report（设备属性上报）
    - device.message：report（设备消息上报）
    - device.message.status：update（设备消息状态变更）
    - batchtask：update （批量任务状态变更）
    - product：create（产品添加）
    - product：delete（产品删除）
    - product：update（产品更新）
    - device.command.status：update（设备异步命令状态更新）
  rules.[N].app_type
    string    租户规则的生效范围，取值如下：
    - GLOBAL：生效范围为租户级
    - APP：生效范围为资源空间级。
  rules.[N].app_id
    string    资源空间ID
  rules.[N].select
    string    用户自定义sql select语句，最大长度2500，该参数仅供标准版和企业版用户使用。
  rules.[N].where
    string    用户自定义sql where语句，最大长度2500，该参数仅供标准版和企业版用户使用。
  rules.[N].active
    boolean    规则条件的状态是否为激活。
  count
    integer    满足查询条件的记录总数。
  marker
    string    本次分页查询结果中最后一条记录的ID，可在下一次分页查询时使用。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 10,
  "marker": "5c90fa7d3c4e4405e8525079",
  "rules": [
    {
      "active": true,
      "app_id": "1a7ffc5c-d89c-44dd-8265-b1653d951ce0",
      "app_type": "GLOBAL",
      "description": "description",
      "rule_id": "5bcaddda-75bf-4623-8c8d-26175c41fcca",
      "rule_name": "rulename",
      "select": "*",
      "subject": {
        "event": "create",
        "resource": "device"
      },
      "where": "product_id='d89c-44dd-8265-b1653d951ce0'"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
