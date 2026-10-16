# ListProtocolConfigs

提供查询泛协议配置列表的功能，仅企业版白名单支持。

- 云服务：IoTDA（IoTDA）
- 接口版本：v5
- 请求方式：`GET /v5/iot/{{project_id}}/protocol-configs`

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
    optional    string    header    **参数说明**：Sp用户Token。通过调用IoBPS服务获取SP用户Token。
  --Stage-Auth-Token
    optional    string    header    **参数说明**：Stage用户的Token, 仅提供给IoStage服务使用。
  --limit
    optional    integer    query    分页查询时每页显示的记录数，默认值为10，取值范围1-50的整数。
  --marker
    optional    string    query    上一次分页查询结果中最后一条记录的ID，在上一次分页查询时由物联网平台返回获得。分页查询时物联网平台是按marker也就是记录ID降序查询的，越新的数据记录ID也会越大。若填写marker，则本次只查询记录ID小于marker的数据记录。若不填写，则从记录ID最大也就是最新的一条数据开始查询。如果需要依次查询所有数据，则每次查询时必须填写上一次查询响应中的marker值。
  --offset
    optional    integer    query    表示从marker后偏移offset条记录开始查询。默认为0，取值范围为0-500的整数。当offset为0时，表示从marker后第一条记录开始输出。限制offset最大值是出于API性能考虑，您可以搭配marker使用该参数实现翻页，例如每页50条记录，1-11页内都可以直接使用offset跳转到指定页，但到11页后，由于offset限制为500，您需要使用第11页返回的marker作为下次查询的marker，以实现翻页到12-22页。
```

## 请求示例

1. 执行 `hcloud IoTDA ListProtocolConfigs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTDA ListProtocolConfigs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value",
    "offset": 1
  }
}
```

```bash
hcloud IoTDA ListProtocolConfigs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  protocol_configs.[N].protocol_id
    string    **参数说明**：泛协议配置ID。
  protocol_configs.[N].port
    integer    **参数说明**：泛协议配置的端口号。
  protocol_configs.[N].keepalive_timeout
    integer    **参数说明**：连接空闲断链时间，单位（s）。
  protocol_configs.[N].protocol_type
    string    **参数说明**：协议类型。
    **取值范围**：
    - TCP：通用TCP协议接入
  protocol_configs.[N].description
    string    **参数说明**：泛协议的描述信息。
    **取值范围**：长度不超过2048，只允许中文、字母、数字、以及_?'#().,&%@!-等字符的组合
  protocol_configs.[N].ssl_enable
    boolean    **参数说明**：是否开启tls加密传输。
  protocol_configs.[N].frame_decode_configs.[N].frame_decode_type
    string    **参数说明**：拆包组包规则。
    **取值范围**：
    - DELIMITER：通过特定分隔符（如逗号、换行符等）来拆分或组合数据包。
    - FIXED_LENGTH：按照固定的字节长度，对每一帧数据进行拆分或组合。
    - FIELD_LENGTH：每一帧的长度可变，通过数据包中携带的长度字段信息进行拆分或组合。
  protocol_configs.[N].frame_decode_configs.[N].max_frame_length
    integer    **参数说明**：单个帧的最大长度。拆包规则为DELIMITER|FIELD_LENGTH时，该参数必选。
  protocol_configs.[N].frame_decode_configs.[N].delimiter
    string    **参数说明**：分隔符，hex string格式。拆包规则为DELIMITER，该参数必选。
  protocol_configs.[N].frame_decode_configs.[N].fixed_frame_length
    integer    **参数说明**：单个帧的固定长度。拆包规则为FIXED_LENGTH，该参数必选。
  protocol_configs.[N].frame_decode_configs.[N].field_offset
    integer    **参数说明**：指定长度字段在数据包中的起始位置（偏移量）。拆包规则为FIELD_LENGTH ，该参数必选。
  protocol_configs.[N].frame_decode_configs.[N].field_length
    integer    **参数说明**：指定长度字段占用的字节数。拆包规则为FIELD_LENGTH，该参数必选。
  protocol_configs.[N].frame_decode_configs.[N].initial_bytes
    string    **参数说明**：起始字符，hex string格式。拆包规则为FIXED_LENGTH，该参数可选。
  protocol_configs.[N].frame_decode_configs.[N].adjustment_length
    integer    **参数说明**：调整长度字段的值。拆包规则为FIELD_LENGTH，该参数可选。
  protocol_configs.[N].frame_decode_configs.[N].initial_bytes_to_strip
    integer    **参数说明**：指定解码后从数据包中去掉的字节数。通常用于去掉长度字段，只保留数据内容。拆包规则为FIELD_LENGTH，该参数可选。
  protocol_configs.[N].codec_mode
    string    **参数说明**：编解码类型。
    **取值范围**：
    - FGS：将编解码插件以函数形式部署到FunctionGraph。
    - PLUGIN：将编解码插件以OSGI插件形式部署到设备接入平台，使用该方式需提工单联系技术支持。
  protocol_configs.[N].func_urn
    string    **参数说明**：函数的URN（Uniform Resource Name），唯一标识函数，采用FGS进行编解码的对应函数地址。
    **取值范围**：长度不超过256，只允许字母、数字、下划线（_）、连接符（-）、分隔符（:）的组合。
  protocol_configs.[N].create_time
    string    **参数说明**：在物联网平台查询自定义鉴权的时间。格式：yyyyMMdd'T'HHmmss'Z'，如：20151212T121212Z。
  protocol_configs.[N].update_time
    string    **参数说明**：在物联网平台更新查询自定义鉴权的时间。格式：yyyyMMdd'T'HHmmss'Z'，如：20151212T121212Z。
  page.count
    integer    满足查询条件的记录总数。
  page.marker
    string    本次分页查询结果中最后一条记录的ID，可在下一次分页查询时使用。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page": {
    "count": 1,
    "marker": "ffffffffffffffffffffffffffffffff"
  },
  "protocol_configs": [
    {
      "codec_mode": "FGS",
      "create_time": "20231031T070547Z",
      "description": "tcp protocol",
      "frame_decode_configs": [
        {
          "delimiter": "]",
          "frame_decode_type": "DELIMITER",
          "max_frame_length": 200
        }
      ],
      "func_urn": "urn:fss:cn-north-5:d92d9c5eb8e347b5bb31ecfe5bc0c4e1:function:default:mqtt_auth:latest",
      "keepalive_timeout": 600,
      "port": 6886,
      "protocol_id": "9739d740-4da1-46e1-8075-77145265cd92",
      "protocol_type": "TCP",
      "ssl_enable": true,
      "update_time": "20231031T070547Z"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
