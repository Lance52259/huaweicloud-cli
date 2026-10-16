# ListDeviceAuthorizers

应用服务器可调用此接口在物联网平台查询自定义鉴权列表。

- 云服务：IoTDA（IoTDA）
- 接口版本：v5
- 请求方式：`GET /v5/iot/{{project_id}}/device-authorizers`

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
  --authorizer_name
    optional    string    query    **参数说明**：自定义鉴权名称，同一租户下的自定义鉴权器名称不能重复。
    **取值范围**：长度不超过128，只允许字母、数字、下划线（_）、连接符（-）的组合。
  --limit
    optional    integer    query    **参数说明**：分页查询时每页显示的记录数。
    **取值范围**：1-50的整数，默认值为10。
  --marker
    optional    string    query    **参数说明**：上一次分页查询结果中最后一条记录的ID，在上一次分页查询时由物联网平台返回获得。分页查询时物联网平台是按marker也就是记录ID降序查询的，越新的数据记录ID也会越大。若填写marker，则本次只查询记录ID小于marker的数据记录。若不填写，则从记录ID最大也就是最新的一条数据开始查询。如果需要依次查询所有数据，则每次查询时必须填写上一次查询响应中的marker值。
    **取值范围**：长度为24的十六进制字符串，默认值为ffffffffffffffffffffffff。
  --offset
    optional    integer    query    **参数说明**：表示从marker后偏移offset条记录开始查询。默认为0，取值范围为0-500的整数。当offset为0时，表示从marker后第一条记录开始输出。限制offset最大值是出于API性能考虑，您可以搭配marker使用该参数实现翻页，例如每页50条记录，1-11页内都可以直接使用offset跳转到指定页，但到11页后，由于offset限制为500，您需要使用第11页返回的marker作为下次查询的marker，以实现翻页到12-22页。
    **取值范围**：0-500的整数，默认为0。
```

## 请求示例

1. 执行 `hcloud IoTDA ListDeviceAuthorizers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTDA ListDeviceAuthorizers --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "authorizer_name": "value",
    "limit": 1,
    "marker": "value",
    "offset": 1
  }
}
```

```bash
hcloud IoTDA ListDeviceAuthorizers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  authorizers.[N].authorizer_id
    string    **参数说明**：自定义鉴权ID。
  authorizers.[N].authorizer_name
    string    **参数说明**：自定义鉴权器名称，同一租户下的自定义鉴权器名称不能重复。
    **取值范围**：长度不超过128，只允许字母、数字、下划线（_）、连接符（-）的组合。
  authorizers.[N].func_name
    string    **参数说明**：自定义鉴权器对应的函数名称。
  authorizers.[N].func_urn
    string    **参数说明**：函数的URN（Uniform Resource Name），唯一标识函数，即自定义鉴权器对应的处理函数地址。
  authorizers.[N].signing_enable
    boolean    **参数说明**：是否启动签名校验，启动签名校验后不满足签名要求的鉴权信息将被拒绝，以减少无效的函数调用。推荐用户进行安全的签名校验，默认开启。
  authorizers.[N].default_authorizer
    boolean    **参数说明**：当前自定义鉴权是否为默认的鉴权方式，默认为false，当设置为true时，用户所有支持SNI的设备，如果在鉴权时不指定使用特定的设备鉴权，将统一使用当前鉴权器策略进行鉴权。
  authorizers.[N].status
    string    **参数说明**：是否激活该鉴权方式
    - ACTIVE：该鉴权为激活状态。
    - INACTIVE：该鉴权为停用状态。
  authorizers.[N].cache_enable
    boolean    **参数说明**：是否开启缓存，默认为false，设备为true时，当设备入参（username，clientId，password，以及证书信息，函数urn）不变时，当缓存结果存在时，将直接使用缓存结果，建议在调试时设置为false，生产时设置为true，避免频繁调用函数。
  authorizers.[N].create_time
    string    在物联网平台查询自定义鉴权的时间。格式：yyyyMMdd'T'HHmmss'Z'，如：20151212T121212Z。
  authorizers.[N].update_time
    string    在物联网平台更新查询自定义鉴权的时间。格式：yyyyMMdd'T'HHmmss'Z'，如：20151212T121212Z。
  page.count
    integer    满足查询条件的记录总数。
  page.marker
    string    本次分页查询结果中最后一条记录的ID，可在下一次分页查询时使用。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "authorizers": [
    {
      "authorizer_id": "5c90fa7d3c4e4405e8525079",
      "authorizer_name": "myTest",
      "cache_enable": false,
      "create_time": "20231031T070547Z",
      "default_authorizer": false,
      "func_name": "mqtt_auth",
      "func_urn": "urn:fss:cn-north-5:d92d9c5eb8e347b5bb31ecfe5bc0c4e1:function:default:mqtt_auth:lates",
      "signing_enable": true,
      "status": "ACTIVE",
      "update_time": "20231031T070547Z"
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
