# CreateProtocolConfig

提供创建泛协议配置的功能，仅企业版白名单支持。

- 云服务：IoTDA（IoTDA）
- 接口版本：v5
- 请求方式：`POST /v5/iot/{{project_id}}/protocol-configs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Instance-Id
    optional    string    header    **参数说明**：实例ID。物理多租下各实例的唯一标识，建议携带该参数，在使用专业版时必须携带该参数。您可以在IoTDA管理控制台界面，选择左侧导航栏“总览”页签查看当前实例的ID，具体获取方式请参考[[查看实例详情](https://support.huaweicloud.com/usermanual-iothub/iot_01_0079.html#section1)](tag:hws) [[查看实例详情](https://support.huaweicloud.com/intl/zh-cn/usermanual-iothub/iot_01_0079.html#section1)](tag:hws_hk)。
  --Sp-Auth-Token
    optional    string    header    **参数说明**：Sp用户Token。通过调用IoBPS服务获取SP用户Token。
  --Stage-Auth-Token
    optional    string    header    **参数说明**：Stage用户的Token, 仅提供给IoStage服务使用。
  --codec_mode
    required    string    body    **参数说明**：编解码类型。
    **取值范围**：
    - FGS：将编解码插件以函数形式部署到FunctionGraph。
    - PLUGIN：将编解码插件以OSGI插件形式部署到设备接入平台，使用该方式需提工单联系技术支持。
  --port
    required    integer    body    **参数说明**：泛协议配置的端口号。
  --protocol_type
    required    string    body    **参数说明**：协议类型。
    **取值范围**：
    - TCP：通用TCP协议接入
  --description
    optional    string    body    **参数说明**：泛协议的描述信息。
    **取值范围**：长度不超过2048，只允许中文、字母、数字、以及_?'#().,&%@!-等字符的组合
  --frame_decode_configs.[N].adjustment_length
    optional    integer    body    **参数说明**：调整长度字段的值。拆包规则为FIELD_LENGTH，该参数可选。
  --frame_decode_configs.[N].delimiter
    optional    string    body    **参数说明**：分隔符，hex string格式。拆包规则为DELIMITER，该参数必选。
  --frame_decode_configs.[N].field_length
    optional    integer    body    **参数说明**：指定长度字段占用的字节数。拆包规则为FIELD_LENGTH，该参数必选。
  --frame_decode_configs.[N].field_offset
    optional    integer    body    **参数说明**：指定长度字段在数据包中的起始位置（偏移量）。拆包规则为FIELD_LENGTH ，该参数必选。
  --frame_decode_configs.[N].fixed_frame_length
    optional    integer    body    **参数说明**：单个帧的固定长度。拆包规则为FIXED_LENGTH，该参数必选。
  --frame_decode_configs.[N].frame_decode_type
    optional    string    body    **参数说明**：拆包组包规则。
    **取值范围**：
    - DELIMITER：通过特定分隔符（如逗号、换行符等）来拆分或组合数据包。
    - FIXED_LENGTH：按照固定的字节长度，对每一帧数据进行拆分或组合。
    - FIELD_LENGTH：每一帧的长度可变，通过数据包中携带的长度字段信息进行拆分或组合。
  --frame_decode_configs.[N].initial_bytes
    optional    string    body    **参数说明**：起始字符，hex string格式。拆包规则为FIXED_LENGTH，该参数可选。
  --frame_decode_configs.[N].initial_bytes_to_strip
    optional    integer    body    **参数说明**：指定解码后从数据包中去掉的字节数。通常用于去掉长度字段，只保留数据内容。拆包规则为FIELD_LENGTH，该参数可选。
  --frame_decode_configs.[N].max_frame_length
    optional    integer    body    **参数说明**：单个帧的最大长度。拆包规则为DELIMITER|FIELD_LENGTH时，该参数必选。
  --func_urn
    optional    string    body    **参数说明**：函数的URN（Uniform Resource Name），唯一标识函数，采用FGS进行编解码的对应函数地址。
    **取值范围**：长度不超过256，只允许字母、数字、下划线（_）、连接符（-）、分隔符（:）的组合。
  --keepalive_timeout
    optional    integer    body    **参数说明**：连接空闲断链时间，单位（s）。
  --ssl_enable
    optional    boolean    body    **参数说明**：是否开启tls加密传输。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IoTDA CreateProtocolConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTDA CreateProtocolConfig --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "codec_mode": "string",
    "description": "tcp protocol",
    "frame_decode_configs": [
      {
        "adjustment_length": 8,
        "delimiter": "02",
        "field_length": 8,
        "field_offset": 2,
        "fixed_frame_length": 20,
        "frame_decode_type": "DELIMITER",
        "initial_bytes": "02",
        "initial_bytes_to_strip": 2,
        "max_frame_length": 200
      }
    ],
    "func_urn": "urn:fss:cn-north-5:d92d9c5eb8e347b5bb31ecfe5bc0c4e1:function:default:mqtt_auth:latest",
    "keepalive_timeout": 600,
    "port": 6886,
    "protocol_type": "string",
    "ssl_enable": true
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IoTDA CreateProtocolConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  protocol_id
    string    **参数说明**：泛协议配置ID。
  port
    integer    **参数说明**：泛协议配置的端口号。
  keepalive_timeout
    integer    **参数说明**：连接空闲断链时间，单位（s）。
  protocol_type
    string    **参数说明**：协议类型。
    **取值范围**：
    - TCP：通用TCP协议接入
  description
    string    **参数说明**：泛协议的描述信息。
    **取值范围**：长度不超过2048，只允许中文、字母、数字、以及_?'#().,&%@!-等字符的组合
  ssl_enable
    boolean    **参数说明**：是否开启tls加密传输。
  frame_decode_configs.[N].frame_decode_type
    string    **参数说明**：拆包组包规则。
    **取值范围**：
    - DELIMITER：通过特定分隔符（如逗号、换行符等）来拆分或组合数据包。
    - FIXED_LENGTH：按照固定的字节长度，对每一帧数据进行拆分或组合。
    - FIELD_LENGTH：每一帧的长度可变，通过数据包中携带的长度字段信息进行拆分或组合。
  frame_decode_configs.[N].max_frame_length
    integer    **参数说明**：单个帧的最大长度。拆包规则为DELIMITER|FIELD_LENGTH时，该参数必选。
  frame_decode_configs.[N].delimiter
    string    **参数说明**：分隔符，hex string格式。拆包规则为DELIMITER，该参数必选。
  frame_decode_configs.[N].fixed_frame_length
    integer    **参数说明**：单个帧的固定长度。拆包规则为FIXED_LENGTH，该参数必选。
  frame_decode_configs.[N].field_offset
    integer    **参数说明**：指定长度字段在数据包中的起始位置（偏移量）。拆包规则为FIELD_LENGTH ，该参数必选。
  frame_decode_configs.[N].field_length
    integer    **参数说明**：指定长度字段占用的字节数。拆包规则为FIELD_LENGTH，该参数必选。
  frame_decode_configs.[N].initial_bytes
    string    **参数说明**：起始字符，hex string格式。拆包规则为FIXED_LENGTH，该参数可选。
  frame_decode_configs.[N].adjustment_length
    integer    **参数说明**：调整长度字段的值。拆包规则为FIELD_LENGTH，该参数可选。
  frame_decode_configs.[N].initial_bytes_to_strip
    integer    **参数说明**：指定解码后从数据包中去掉的字节数。通常用于去掉长度字段，只保留数据内容。拆包规则为FIELD_LENGTH，该参数可选。
  codec_mode
    string    **参数说明**：编解码类型。
    **取值范围**：
    - FGS：将编解码插件以函数形式部署到FunctionGraph。
    - PLUGIN：将编解码插件以OSGI插件形式部署到设备接入平台，使用该方式需提工单联系技术支持。
  func_urn
    string    **参数说明**：函数的URN（Uniform Resource Name），唯一标识函数，采用FGS进行编解码的对应函数地址。
    **取值范围**：长度不超过256，只允许字母、数字、下划线（_）、连接符（-）、分隔符（:）的组合。
  create_time
    string    **参数说明**：在物联网平台查询自定义鉴权的时间。格式：yyyyMMdd'T'HHmmss'Z'，如：20151212T121212Z。
  update_time
    string    **参数说明**：在物联网平台更新查询自定义鉴权的时间。格式：yyyyMMdd'T'HHmmss'Z'，如：20151212T121212Z。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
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
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
