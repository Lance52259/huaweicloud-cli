# ListDevices

应用服务器可调用此接口查询物联网平台中的设备信息列表。

- 云服务：IoTDA（IoTDA）
- 接口版本：v5
- 请求方式：`GET /v5/iot/{{project_id}}/devices`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Instance-Id
    optional    string    header    **参数说明**：实例ID。物理多租下各实例的唯一标识，一般华为云租户无需携带该参数，仅在物理多租场景下从管理面访问API时需要携带该参数。您可以在IoTDA管理控制台界面，选择左侧导航栏“总览”页签查看当前实例的ID
  --app_id
    optional    string    query    **参数说明**：资源空间ID。此参数为非必选参数，存在多资源空间的用户需要使用该接口时，可以携带该参数查询指定资源空间下的设备列表，不携带该参数则会查询该用户下所有设备列表。
    **取值范围**：长度不超过36，只允许字母、数字、下划线（_）、连接符（-）的组合。
  --device_name
    optional    string    query    **参数说明**：设备名称。
    **取值范围**：长度不超过256，只允许中文、字母、数字、以及_?'#().,&%@!-等字符的组合。
  --end_time
    optional    string    query    **参数说明**：查询设备注册时间在endTime之前的记录，格式：yyyyMMdd'T'HHmmss'Z'，如20151212T121212Z。
  --gateway_id
    optional    string    query    **参数说明**：网关ID，用于标识设备所属的父设备，即父设备的设备ID。携带该参数时，表示查询该设备下的子设备，默认查询下一级子设备，如果需要查询该设备下所有各级子设备，请同时携带is_cascade_query参数为true；不携带该参数时，表示查询用户下所有设备。
    **取值范围**：长度不超过128，只允许字母、数字、下划线（_）、连接符（-）的组合。
  --is_cascade_query
    optional    boolean    query    **参数说明**：是否级联查询，该参数仅在同时携带gateway_id时生效。默认值为false。
    **取值范围**：
    - true：表示查询设备ID等于gateway_id参数的设备下的所有各级子设备。
    - false：表示查询设备ID等于gateway_id参数的设备下的一级子设备。
  --limit
    optional    integer    query    **参数说明**：分页查询时每页显示的记录数。
    **取值范围**：1-50的整数，默认值为10。
  --marker
    optional    string    query    **参数说明**：上一次分页查询结果中最后一条记录的ID，在上一次分页查询时由物联网平台返回获得。分页查询时物联网平台是按marker也就是记录ID降序查询的，越新的数据记录ID也会越大。若填写marker，则本次只查询记录ID小于marker的数据记录。若不填写，则从记录ID最大也就是最新的一条数据开始查询。如果需要依次查询所有数据，则每次查询时必须填写上一次查询响应中的marker值。
    **取值范围**：长度为24的十六进制字符串，默认值为ffffffffffffffffffffffff。
  --node_id
    optional    string    query    **参数说明**：设备标识码，通常使用IMEI、MAC地址或Serial No作为node_id。
    **取值范围**：长度不超过64，只允许字母、数字、下划线（_）、连接符（-）的组合。
  --offset
    optional    integer    query    **参数说明**：表示从marker后偏移offset条记录开始查询。默认为0，取值范围为0-500的整数。当offset为0时，表示从marker后第一条记录开始输出。限制offset最大值是出于API性能考虑，您可以搭配marker使用该参数实现翻页，例如每页50条记录，1-11页内都可以直接使用offset跳转到指定页，但到11页后，由于offset限制为500，您需要使用第11页返回的marker作为下次查询的marker，以实现翻页到12-22页。
    **取值范围**：0-500的整数，默认为0。
  --product_id
    optional    string    query    **参数说明**：设备关联的产品ID，用于唯一标识一个产品模型，创建产品后获得。方法请参见 [[创建产品](https://support.huaweicloud.com/api-iothub/iot_06_v5_0050.html)](tag:hws)[[创建产品](https://support.huaweicloud.com/intl/zh-cn/api-iothub/iot_06_v5_0050.html)](tag:hws_hk)。
    **取值范围**：长度不超过36，只允许字母、数字、下划线（_）、连接符（-）的组合。
  --start_time
    optional    string    query    **参数说明**：查询设备注册时间在startTime之后的记录，格式：yyyyMMdd'T'HHmmss'Z'，如20151212T121212Z。
```

## 请求示例

1. 执行 `hcloud IoTDA ListDevices --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTDA ListDevices --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app_id": "value",
    "device_name": "value",
    "end_time": "value",
    "gateway_id": "value",
    "is_cascade_query": true,
    "limit": 1,
    "marker": "value",
    "node_id": "value",
    "offset": 1,
    "product_id": "value",
    "start_time": "value"
  }
}
```

```bash
hcloud IoTDA ListDevices --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  devices.[N].app_id
    string    资源空间ID。
  devices.[N].app_name
    string    资源空间名称。
  devices.[N].device_id
    string    设备ID，用于唯一标识一个设备。在注册设备时直接指定，或者由物联网平台分配获得。由物联网平台分配时，生成规则为"product_id" + "_" + "node_id"拼接而成。
  devices.[N].node_id
    string    设备标识码，通常使用IMEI、MAC地址或Serial No作为node_id。
  devices.[N].gateway_id
    string    网关ID，用于标识设备所属的父设备，即父设备的设备ID。当设备是直连设备时，gateway_id与设备的device_id一致。当设备是非直连设备时，gateway_id为设备所关联的父设备的device_id。
  devices.[N].device_name
    string    设备名称。
  devices.[N].node_type
    string    设备节点类型。
    - ENDPOINT：非直连设备。
    - GATEWAY：直连设备或网关。
    - UNKNOWN：未知。
  devices.[N].description
    string    设备的描述信息。
  devices.[N].fw_version
    string    设备的固件版本。
  devices.[N].sw_version
    string    设备的软件版本。
  devices.[N].device_sdk_version
    string    设备的sdk信息。
  devices.[N].product_id
    string    设备关联的产品ID，用于唯一标识一个产品模型。
  devices.[N].product_name
    string    设备关联的产品名称。
  devices.[N].status
    string    设备的状态。
    - ONLINE：设备在线。
    - OFFLINE：设备离线。
    - ABNORMAL：设备异常。
    - INACTIVE：设备未激活。
    - FROZEN：设备冻结。
  devices.[N].tags.[N].tag_key
    string    **参数说明**：标签键，在同一资源下标签键唯一。绑定资源时，如果设置的键已存在，则将覆盖之前的标签值。如果设置的键值不存在，则新增标签。
    **取值范围**：长度不超过64，只允许中文、字母、数字、以及_.-等字符的组合。
  devices.[N].tags.[N].tag_value
    string    **参数说明**：标签值。
    **取值范围**：长度不超过128，只允许中文、字母、数字、以及_.-等字符的组合。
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
      "app_name": "testAPP01",
      "description": "watermeter device",
      "device_id": "d4922d8a-6c8e-4396-852c-164aefa6638f",
      "device_name": "dianadevice",
      "fw_version": "1.1.0",
      "gateway_id": "d4922d8a-6c8e-4396-852c-164aefa6638f",
      "node_id": "ABC123456789",
      "node_type": "ENDPOINT",
      "product_id": "b640f4c203b7910fc3cbd446ed437cbd",
      "product_name": "Thermometer",
      "status": "INACTIVE",
      "sw_version": "1.1.0",
      "tags": [
        {
          "tag_key": "testTagName",
          "tag_value": "testTagValue"
        }
      ]
    }
  ],
  "page": {
    "count": 100,
    "marker": "5c8f3d2d3df1f10d803adbda"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
