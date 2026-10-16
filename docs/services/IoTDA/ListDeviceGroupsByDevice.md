# ListDeviceGroupsByDevice

应用服务器可调用此接口查询物联网平台中的某个设备加入的设备组信息列表。仅标准版实例、企业版实例支持该接口调用，基础版不支持。

- 云服务：IoTDA（IoTDA）
- 接口版本：v5
- 请求方式：`POST /v5/iot/{{project_id}}/devices/{{device_id}}/list-device-group`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Instance-Id
    optional    string    header    **参数说明**：实例ID。物理多租下各实例的唯一标识，建议携带该参数，在使用专业版时必须携带该参数。您可以在IoTDA管理控制台界面，选择左侧导航栏“总览”页签查看当前实例的ID，具体获取方式请参考[[查看实例详情](https://support.huaweicloud.com/usermanual-iothub/iot_01_0079.html#section1)](tag:hws) [[查看实例详情](https://support.huaweicloud.com/intl/zh-cn/usermanual-iothub/iot_01_0079.html#section1)](tag:hws_hk)。
  --Sp-Auth-Token
    optional    string    header    Sp用户Token。通过调用IoBPS服务获取SP用户Token
  --device_id
    required    string    path    **参数说明**：设备ID，用于唯一标识一个设备。在注册设备时直接指定，或者由物联网平台分配获得。
    **取值范围**：长度不超过128，只允许字母、数字、下划线（_）、连接符（-）的组合。
```

## 请求示例

```bash
hcloud IoTDA ListDeviceGroupsByDevice --cli-profile=profileName --project_id=value --device_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  device_groups.[N].group_id
    string    设备组ID，用于唯一标识一个设备组，在创建设备组时由物联网平台分配。
  device_groups.[N].name
    string    设备组名称，单个资源空间下不可重复。
  device_groups.[N].description
    string    设备组描述。
  device_groups.[N].super_group_id
    string    父设备组ID，该设备组的父设备组ID。
  device_groups.[N].group_type
    string    **参数说明**：设备组类型，默认为静态设备组；当设备组类型为动态设备组时，需要填写动态设备组规则
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "device_groups": [
    {
      "description": "群组A",
      "group_id": "04ed32dc1b0025b52fe3c01a27c2babc",
      "group_type": "STATIC",
      "name": "GroupA",
      "super_group_id": "04ed32dc1b0025b52fe3c01a27c2b0a8"
    }
  ],
  "page": {
    "count": 10,
    "marker": "5c90fa7d3c4e4405e8525079"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
