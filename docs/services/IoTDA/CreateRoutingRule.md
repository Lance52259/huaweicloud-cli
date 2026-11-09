# CreateRoutingRule

应用服务器可调用此接口在物联网平台创建一条规则触发条件。

- 云服务：IoTDA（IoTDA）
- 接口版本：v5
- 请求方式：`POST /v5/iot/{{project_id}}/routing-rule/rules`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Instance-Id
    optional    string    header    **参数说明**：实例ID。物理多租下各实例的唯一标识，一般华为云租户无需携带该参数，仅在物理多租场景下从管理面访问API时需要携带该参数。您可以在IoTDA管理控制台界面，选择左侧导航栏“总览”页签查看当前实例的ID。
  --subject.event
    required    string    body    **参数说明**：资源事件。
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
  --subject.resource
    required    string    body    **参数说明**：资源名称。
    **取值范围**：
    - device：设备。
    - device.property：设备属性。
    - device.message：设备消息。
    - device.message.status：设备消息状态。
    - device.status：设备状态。
    - batchtask：批量任务。
    - product：产品。
    - device.command.status：设备异步命令状态。
  --app_id
    optional    string    body    **参数说明**：资源空间ID。。
    **取值范围**：长度不超过36，只允许字母、数字、下划线（_）、连接符（-）的组合。
  --app_type
    optional    string    body    **参数说明**：租户规则的生效范围，默认GLOBAL，。
    **取值范围**：
    - GLOBAL：生效范围为租户级。
    - APP：生效范围为资源空间级。如果类型为APP，创建的规则生效范围为携带的app_id指定的资源空间，不携带app_id则创建规则生效范围为[[默认资源空间](https://support.huaweicloud.com/usermanual-iothub/iot_01_0006.html#section0)](tag:hws)[[默认资源空间](https://support.huaweicloud.com/intl/zh-cn/usermanual-iothub/iot_01_0006.html#section0)](tag:hws_hk)。
  --description
    optional    string    body    **参数说明**：用户自定义的规则描述。
  --rule_name
    optional    string    body    **参数说明**：规则名称。
    **取值范围**：长度不超过256，只允许中文、字母、数字、以及_?'#().,&%@!-等字符的组合
  --select
    optional    string    body    **参数说明**：用户自定义sql select语句，最大长度2500，该参数仅供标准版和企业版用户使用。可填参数可参考帮助文档数据下各接口的请求参数，如notify_data.body。
  --where
    optional    string    body    **参数说明**：用户自定义sql where语句，最大长度2500，该参数仅供标准版和企业版用户使用可填参数可参考帮助文档数据下各接口的请求参数，如notify_data.body。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IoTDA CreateRoutingRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTDA CreateRoutingRule --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "app_id": "1a7ffc5c-d89c-44dd-8265-b1653d951ce0",
    "app_type": "GLOBAL",
    "description": "description",
    "rule_name": "rulename",
    "select": "*",
    "subject": {
      "event": "create",
      "resource": "device"
    },
    "where": "product_id='d89c-44dd-8265-b1653d951ce0'"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IoTDA CreateRoutingRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  rule_id
    string    规则触发条件ID，用于唯一标识一个规则触发条件，在创建规则条件时由物联网平台分配获得。
  rule_name
    string    用户自定义的规则名称。
  description
    string    用户自定义的规则描述。
  subject.resource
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
  subject.event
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
  app_type
    string    租户规则的生效范围，取值如下：
    - GLOBAL：生效范围为租户级
    - APP：生效范围为资源空间级。
  app_id
    string    资源空间ID
  select
    string    用户自定义sql select语句，最大长度2500，该参数仅供标准版和企业版用户使用。
  where
    string    用户自定义sql where语句，最大长度2500，该参数仅供标准版和企业版用户使用。
  active
    boolean    规则条件的状态是否为激活。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "active": false,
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
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
