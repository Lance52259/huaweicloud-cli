# ListDeviceByDeviceCertificate

应用服务器可调用此接口在物联网平台查询使用指定设备证书的设备列表。

- 云服务：IoTDA（IoTDA）
- 接口版本：v5
- 请求方式：`POST /v5/iot/{{project_id}}/device-certificates/{{certificate_id}}/list-device`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Instance-Id
    optional    string    header    **参数说明**：实例ID。物理多租下各实例的唯一标识，建议携带该参数，在使用专业版时必须携带该参数。您可以在IoTDA管理控制台界面，选择左侧导航栏“总览”页签查看当前实例的ID，具体获取方式请参考[[查看实例详情](https://support.huaweicloud.com/usermanual-iothub/iot_01_0121.html)](tag:hws) [[查看实例详情](https://support.huaweicloud.com/intl/zh-cn/usermanual-iothub/iot_01_0121.html)](tag:hws_hk)。
  --Sp-Auth-Token
    optional    string    header    Sp用户Token。通过调用IoBPS服务获取SP用户Token
  --certificate_id
    required    string    path    **参数说明**：设备证书ID，用于唯一标识一个设备证书。在注册设备证书时由物联网平台分配获得。
  --limit
    optional    integer    body    **参数说明**：分页查询时每页显示的记录数。
    **取值范围**：1-50的整数，默认值为10。
  --marker
    optional    string    body    **参数说明**：上一次分页查询结果中最后一条记录的ID，在上一次分页查询时由物联网平台返回获得。分页查询时物联网平台是按marker也就是记录ID降序查询的，越新的数据记录ID也会越大。若填写marker，则本次只查询记录ID小于marker的数据记录。若不填写，则从记录ID最大也就是最新的一条数据开始查询。如果需要依次查询所有数据，则每次查询时必须填写上一次查询响应中的marker值。
    **取值范围**：长度为24的十六进制字符串，默认值为ffffffffffffffffffffffff。
  --offset
    optional    integer    body    **参数说明**：表示从marker后偏移offset条记录开始查询。默认为0，取值范围为0-500的整数。当offset为0时，表示从marker后第一条记录开始输出。限制offset最大值是出于API性能考虑，您可以搭配marker使用该参数实现翻页，例如每页50条记录，1-11页内都可以直接使用offset跳转到指定页，但到11页后，由于offset限制为500，您需要使用第11页返回的marker作为下次查询的marker，以实现翻页到12-22页。
    **取值范围**：0-500的整数，默认为0。
```

## 请求示例

1. 执行 `hcloud IoTDA ListDeviceByDeviceCertificate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTDA ListDeviceByDeviceCertificate --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "limit": 1,
    "marker": "value",
    "offset": 1
  },
  "path": {
    "certificate_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud IoTDA ListDeviceByDeviceCertificate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  devices.[N].app_id
    string    资源空间ID。
  devices.[N].device_id
    string    设备ID，用于唯一标识一个设备。在注册设备时直接指定，或者由物联网平台分配获得。由物联网平台分配时，生成规则为"product_id" + "_" + "node_id"拼接而成。
  devices.[N].node_id
    string    设备标识码，通常使用IMEI、MAC地址或Serial No作为node_id。
  devices.[N].gateway_id
    string    网关ID，用于标识设备所属的父设备，即父设备的设备ID。当设备是直连设备时，gateway_id与设备的device_id一致。当设备是非直连设备时，gateway_id为设备所关联的父设备的device_id。
  devices.[N].device_name
    string    设备名称。
  devices.[N].product_id
    string    设备关联的产品ID，用于唯一标识一个产品模型。
  page.count
    integer    满足查询条件的记录总数。
  page.marker
    string    本次分页查询结果中最后一条记录的ID，可在下一次分页查询时使用。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "devices": [
    {
      "app_id": "jeQDJQZltU8iKgFFoW060F5SGZka",
      "device_id": "04ed32dc1b0025b52fe3c01a27c2babc",
      "device_name": "dianadevice",
      "gateway_id": "d4922d8a-6c8e-4396-852c-164aefa6638f",
      "node_id": "ABC123456789",
      "product_id": "b640f4c203b7910fc3cbd446ed437cbd"
    }
  ],
  "page": {
    "count": 1,
    "marker": "66178add3b98944277731d0a"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
