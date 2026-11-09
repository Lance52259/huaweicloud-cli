# AddDeviceGroup

应用服务器可调用此接口新建设备组，一个华为云账号下最多可有1,000个设备组，包括父设备组和子设备组。设备组的最大层级关系不超过5层，即群组形成的关系树最大深度不超过5。

- 云服务：IoTDA（IoTDA）
- 接口版本：v5
- 请求方式：`POST /v5/iot/{{project_id}}/device-group`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Instance-Id
    optional    string    header    **参数说明**：实例ID。物理多租下各实例的唯一标识，一般华为云租户无需携带该参数，仅在物理多租场景下从管理面访问API时需要携带该参数。您可以在IoTDA管理控制台界面，选择左侧导航栏“总览”页签查看当前实例的ID
  --app_id
    optional    string    body    **参数说明**：资源空间ID。此参数为非必选参数，存在多资源空间的用户需要使用该接口时，建议携带该参数指定创建的设备组归属到哪个资源空间下，否则创建的设备组将会归属到[[默认资源空间](https://support.huaweicloud.com/usermanual-iothub/iot_01_0006.html#section0)](tag:hws)[[默认资源空间](https://support.huaweicloud.com/intl/zh-cn/usermanual-iothub/iot_01_0006.html#section0)](tag:hws_hk)下。
    **取值范围**：长度不超过36，只允许字母、数字、下划线（_）、连接符（-）的组合。
  --description
    optional    string    body    **参数说明**：设备组描述。
    **取值范围**：长度不超过64，只允许中文、字母、数字、以及_? '#().,&%@!-等字符的组合。
  --dynamic_group_rule
    optional    string    body    **参数说明**：动态设备组规则语法和高级搜索保持一致，只需要填写where 子句内容，其余子句无需填写，todo补充说明
  --group_type
    optional    string    body    **参数说明**：设备组类型，默认为静态设备组；当设备组类型为动态设备组时，需要填写动态设备组组规则
  --name
    optional    string    body    **参数说明**：设备组名称，单个资源空间下不可重复。
    **取值范围**：长度不超过64，只允许中文、字母、数字、以及_? '#().,&%@!-等字符的组合。
  --super_group_id
    optional    string    body    **参数说明**：父设备组ID，携带该参数时表示在该设备组下创建一个子设备组,动态群组不支持该参数。
    **取值范围**：长度不超过36，十六进制字符串和连接符（-）的组合。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IoTDA AddDeviceGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTDA AddDeviceGroup --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "app_id": "jeQDJQZltU8iKgFFoW060F5SGZka",
    "description": "群组A",
    "dynamic_group_rule": "device_id = 'testDeviceId' and node_id = 'testNodeId'",
    "group_type": "STATIC",
    "name": "GroupA",
    "super_group_id": "04ed32dc1b0025b52fe3c01a27c2b0a8"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IoTDA AddDeviceGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  group_id
    string    设备组ID，用于唯一标识一个设备组，在创建设备组时由物联网平台分配。
  name
    string    设备组名称，单个资源空间下不可重复。
  description
    string    设备组描述。
  super_group_id
    string    父设备组ID，该设备组的父设备组ID。
  group_type
    string    设备组类型，分为动态设备组和静态设备组两种
  dynamic_group_rule
    string    动态设备组规则
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "description": "群组A",
  "group_id": "04ed32dc1b0025b52fe3c01a27c2babc",
  "group_type": "STATIC",
  "name": "GroupA",
  "super_group_id": "04ed32dc1b0025b52fe3c01a27c2b0a8"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
