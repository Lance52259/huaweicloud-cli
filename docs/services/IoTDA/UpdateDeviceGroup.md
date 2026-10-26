# UpdateDeviceGroup

应用服务器可调用此接口修改物联网平台中指定设备组。

- 云服务：IoTDA（IoTDA）
- 接口版本：v5
- 请求方式：`PUT /v5/iot/{{project_id}}/device-group/{{group_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Instance-Id
    optional    string    header    **参数说明**：实例ID。物理多租下各实例的唯一标识，一般华为云租户无需携带该参数，仅在物理多租场景下从管理面访问API时需要携带该参数。您可以在IoTDA管理控制台界面，选择左侧导航栏“总览”页签查看当前实例的ID
  --group_id
    required    string    path    **参数说明**：设备组ID，用于唯一标识一个设备组，在创建设备组时由物联网平台分配。
    **取值范围**：长度不超过36，十六进制字符串和连接符（-）的组合。
  --description
    optional    string    body    **参数说明**：设备组描述。
    **取值范围**：长度不超过64，只允许中文、字母、数字、以及_? '#().,&%@!-等字符的组合。
  --name
    optional    string    body    **参数说明**：设备组名称，单个资源空间下不可重复。
    **取值范围**：长度不超过64，只允许中文、字母、数字、以及_? '#().,&%@!-等字符的组合。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IoTDA UpdateDeviceGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTDA UpdateDeviceGroup --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "value",
    "name": "value"
  },
  "path": {
    "group_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IoTDA UpdateDeviceGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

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

### 成功响应示例（HTTP 200）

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
