# UpdateDevice

更新一个终端设备。

- 云服务：IEF（IEF）
- 接口版本：v1
- 请求方式：`PUT /v2/{{project_id}}/edgemgr/devices/{{device_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ief-instance-id
    optional    string    header    铂金版实例ID，专业版实例为空值
  --device_id
    required    string    path    设备ID
  --device.attributes.{*}.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --device.attributes.{*}.optional
    optional    boolean    body    标识属性是否可选，默认为true
  --device.attributes.{*}.value
    optional    string    body    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --device.description
    optional    string    body    终端设备描述，最大长度255，不允许^ ~ # $ % & * < > ( ) [ ] { } ' " \
```

## 请求示例

1. 执行 `hcloud IEF UpdateDevice --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEF UpdateDevice --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "device": {
      "attributes": {
        "{*}": {
          "metadata": {
            "type": "value"
          },
          "optional": true,
          "value": "value"
        }
      },
      "description": "value"
    }
  },
  "path": {
    "device_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud IEF UpdateDevice --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  device.id
    string    终端设备ID，只允许英文字母、数字、下划线、中划线，必须以英文字母和数字开头，长度限制为24~64之间
  device.name
    string    终端设备名称，只允许中文字符、英文字母、数字、下划线、中划线，长度限制为1~64
  device.access_protocol
    string    访问协议，有如下选项：
    - userdefine：自定义协议
    - modbus：modbus协议
    - opc-ua：opc-ua协议
    默认为userdefine
  device.description
    string    终端设备描述，最大长度255，不允许^ ~ # $ % & * < > ( ) [ ] { } ' " \
  device.project_id
    string    项目ID
  device.created_at
    string    创建时间
  device.updated_at
    string    更新时间
  device.attributes.{*}.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device.attributes.{*}.optional
    boolean    标识属性是否可选，默认为true
  device.attributes.{*}.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device.connection_type
    string    连接类型，默认为edge
  device.twin.{*}.excepted.value
    string    动态属性的初始值，最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device.twin.{*}.actual.value
    string    动态属性的初始值，最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device.twin.{*}.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device.twin.{*}.optional
    boolean    标识属性是否可选，默认为true，继承模板的属性默认为false
  device.access_config.protocol_type.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device.access_config.protocol_type.optional
    boolean    标识属性是否可选，默认为true
  device.access_config.protocol_type.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device.access_config.protocol_name.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device.access_config.protocol_name.optional
    boolean    标识属性是否可选，默认为true
  device.access_config.protocol_name.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device.access_config.slave_id.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device.access_config.slave_id.optional
    boolean    标识属性是否可选，默认为true
  device.access_config.slave_id.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device.access_config.ip.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device.access_config.ip.optional
    boolean    标识属性是否可选，默认为true
  device.access_config.ip.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device.access_config.port.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device.access_config.port.optional
    boolean    标识属性是否可选，默认为true
  device.access_config.port.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device.access_config.serial_port.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device.access_config.serial_port.optional
    boolean    标识属性是否可选，默认为true
  device.access_config.serial_port.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device.access_config.baud_rate.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device.access_config.baud_rate.optional
    boolean    标识属性是否可选，默认为true
  device.access_config.baud_rate.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device.access_config.data_bits.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device.access_config.data_bits.optional
    boolean    标识属性是否可选，默认为true
  device.access_config.data_bits.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device.access_config.stop_bits.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device.access_config.stop_bits.optional
    boolean    标识属性是否可选，默认为true
  device.access_config.stop_bits.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device.access_config.parity_bits.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device.access_config.parity_bits.optional
    boolean    标识属性是否可选，默认为true
  device.access_config.parity_bits.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device.access_config.url.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device.access_config.url.optional
    boolean    标识属性是否可选，默认为true
  device.access_config.url.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device.access_config.sec_mode.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device.access_config.sec_mode.optional
    boolean    标识属性是否可选，默认为true
  device.access_config.sec_mode.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device.access_config.sec_policy.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device.access_config.sec_policy.optional
    boolean    标识属性是否可选，默认为true
  device.access_config.sec_policy.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device.access_config.auth_type.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device.access_config.auth_type.optional
    boolean    标识属性是否可选，默认为true
  device.access_config.auth_type.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device.access_config.username.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device.access_config.username.optional
    boolean    标识属性是否可选，默认为true
  device.access_config.username.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device.access_config.password.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device.access_config.password.optional
    boolean    标识属性是否可选，默认为true
  device.access_config.password.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device.access_config.private_key.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device.access_config.private_key.optional
    boolean    标识属性是否可选，默认为true
  device.access_config.private_key.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device.access_config.certificate.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device.access_config.certificate.optional
    boolean    标识属性是否可选，默认为true
  device.access_config.certificate.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device.access_config.timeout.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device.access_config.timeout.optional
    boolean    标识属性是否可选，默认为true
  device.access_config.timeout.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device.property_visitors.{*}.register_type.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device.property_visitors.{*}.register_type.optional
    boolean    标识属性是否可选，默认为true
  device.property_visitors.{*}.register_type.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device.property_visitors.{*}.access_mode.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device.property_visitors.{*}.access_mode.optional
    boolean    标识属性是否可选，默认为true
  device.property_visitors.{*}.access_mode.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device.property_visitors.{*}.register_index.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device.property_visitors.{*}.register_index.optional
    boolean    标识属性是否可选，默认为true
  device.property_visitors.{*}.register_index.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device.property_visitors.{*}.register_num.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device.property_visitors.{*}.register_num.optional
    boolean    标识属性是否可选，默认为true
  device.property_visitors.{*}.register_num.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device.property_visitors.{*}.scale_index.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device.property_visitors.{*}.scale_index.optional
    boolean    标识属性是否可选，默认为true
  device.property_visitors.{*}.scale_index.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device.property_visitors.{*}.original_datatype.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device.property_visitors.{*}.original_datatype.optional
    boolean    标识属性是否可选，默认为true
  device.property_visitors.{*}.original_datatype.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device.property_visitors.{*}.expected_datatype.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device.property_visitors.{*}.expected_datatype.optional
    boolean    标识属性是否可选，默认为true
  device.property_visitors.{*}.expected_datatype.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device.property_visitors.{*}.is_registerswap.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device.property_visitors.{*}.is_registerswap.optional
    boolean    标识属性是否可选，默认为true
  device.property_visitors.{*}.is_registerswap.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device.property_visitors.{*}.is_swap.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device.property_visitors.{*}.is_swap.optional
    boolean    标识属性是否可选，默认为true
  device.property_visitors.{*}.is_swap.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device.property_visitors.{*}.sample_interval.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device.property_visitors.{*}.sample_interval.optional
    boolean    标识属性是否可选，默认为true
  device.property_visitors.{*}.sample_interval.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device.property_visitors.{*}.data_min.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device.property_visitors.{*}.data_min.optional
    boolean    标识属性是否可选，默认为true
  device.property_visitors.{*}.data_min.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device.property_visitors.{*}.data_max.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device.property_visitors.{*}.data_max.optional
    boolean    标识属性是否可选，默认为true
  device.property_visitors.{*}.data_max.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device.property_visitors.{*}.node_id.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device.property_visitors.{*}.node_id.optional
    boolean    标识属性是否可选，默认为true
  device.property_visitors.{*}.node_id.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device.property_visitors.{*}.browse_name.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device.property_visitors.{*}.browse_name.optional
    boolean    标识属性是否可选，默认为true
  device.property_visitors.{*}.browse_name.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "device": {
    "access_config": {},
    "access_protocol": "",
    "attributes": {
      "username": {
        "metadata": {
          "type": "string"
        },
        "optional": true,
        "value": "test-new"
      }
    },
    "connection_type": "edge",
    "created_at": "2020-09-23T02:00:22.858736Z",
    "description": "new description",
    "id": "1398f13d-f24d-4de4-8cd3-5905db1d6d9f",
    "name": "device",
    "project_id": "05e1aef9040010e22fccc009adecb056",
    "updated_at": "2020-09-23T02:12:46Z"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
