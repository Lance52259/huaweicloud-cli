# ListDevices

该API用于查询终端设备列表。

- 云服务：IEF（IEF）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/edgemgr/devices`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ief-instance-id
    optional    string    header    铂金版实例ID，专业版实例为空值
  --is_binding
    optional    string    query    是否绑定到边缘节点，为“true”时返回所有已绑定到节点的设备列表；为“false”则返回未绑定节点的设备列表。
  --limit
    optional    string    query    每页显示的条目数量，取值范围1~1000，默认为1000
  --name
    optional    string    query    终端设备名称，模糊匹配
  --node_id
    optional    string    query    节点ID, 精确匹配
  --offset
    optional    string    query    查询的起始位置，取值范围为非负整数，默认为0
  --tags
    optional    string    query    标签的key和value通过点连接，
    多个标签通过逗号连接，如：tags=key1.value1,key2.value2
```

## 请求示例

1. 执行 `hcloud IEF ListDevices --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEF ListDevices --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "is_binding": "value",
    "limit": "value",
    "name": "value",
    "node_id": "value",
    "offset": "value",
    "tags": "value"
  }
}
```

```bash
hcloud IEF ListDevices --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  devices.[N].id
    string    终端设备ID，只允许英文字母、数字、下划线、中划线，必须以英文字母和数字开头，长度限制为24~64之间
  devices.[N].name
    string    终端设备名称，只允许中文字符、英文字母、数字、下划线、中划线，长度限制为1~64
  devices.[N].access_protocol
    string    访问协议，有如下选项：
    - userdefine：自定义协议
    - modbus：modbus协议
    - opc-ua：opc-ua协议
    默认为userdefine
  devices.[N].description
    string    终端设备描述，最大长度255，不允许^ ~ # $ % & * < > ( ) [ ] { } ' " \
  devices.[N].project_id
    string    项目ID
  devices.[N].created_at
    string    创建时间
  devices.[N].updated_at
    string    更新时间
  devices.[N].attributes.{*}.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  devices.[N].attributes.{*}.optional
    boolean    标识属性是否可选，默认为true
  devices.[N].attributes.{*}.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  devices.[N].connection_type
    string    连接类型，默认为edge
  devices.[N].twin.{*}.excepted.value
    string    动态属性的初始值，最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  devices.[N].twin.{*}.actual.value
    string    动态属性的初始值，最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  devices.[N].twin.{*}.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  devices.[N].twin.{*}.optional
    boolean    标识属性是否可选，默认为true，继承模板的属性默认为false
  devices.[N].access_config.protocol_type.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  devices.[N].access_config.protocol_type.optional
    boolean    标识属性是否可选，默认为true
  devices.[N].access_config.protocol_type.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  devices.[N].access_config.protocol_name.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  devices.[N].access_config.protocol_name.optional
    boolean    标识属性是否可选，默认为true
  devices.[N].access_config.protocol_name.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  devices.[N].access_config.slave_id.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  devices.[N].access_config.slave_id.optional
    boolean    标识属性是否可选，默认为true
  devices.[N].access_config.slave_id.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  devices.[N].access_config.ip.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  devices.[N].access_config.ip.optional
    boolean    标识属性是否可选，默认为true
  devices.[N].access_config.ip.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  devices.[N].access_config.port.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  devices.[N].access_config.port.optional
    boolean    标识属性是否可选，默认为true
  devices.[N].access_config.port.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  devices.[N].access_config.serial_port.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  devices.[N].access_config.serial_port.optional
    boolean    标识属性是否可选，默认为true
  devices.[N].access_config.serial_port.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  devices.[N].access_config.baud_rate.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  devices.[N].access_config.baud_rate.optional
    boolean    标识属性是否可选，默认为true
  devices.[N].access_config.baud_rate.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  devices.[N].access_config.data_bits.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  devices.[N].access_config.data_bits.optional
    boolean    标识属性是否可选，默认为true
  devices.[N].access_config.data_bits.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  devices.[N].access_config.stop_bits.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  devices.[N].access_config.stop_bits.optional
    boolean    标识属性是否可选，默认为true
  devices.[N].access_config.stop_bits.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  devices.[N].access_config.parity_bits.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  devices.[N].access_config.parity_bits.optional
    boolean    标识属性是否可选，默认为true
  devices.[N].access_config.parity_bits.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  devices.[N].access_config.url.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  devices.[N].access_config.url.optional
    boolean    标识属性是否可选，默认为true
  devices.[N].access_config.url.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  devices.[N].access_config.sec_mode.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  devices.[N].access_config.sec_mode.optional
    boolean    标识属性是否可选，默认为true
  devices.[N].access_config.sec_mode.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  devices.[N].access_config.sec_policy.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  devices.[N].access_config.sec_policy.optional
    boolean    标识属性是否可选，默认为true
  devices.[N].access_config.sec_policy.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  devices.[N].access_config.auth_type.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  devices.[N].access_config.auth_type.optional
    boolean    标识属性是否可选，默认为true
  devices.[N].access_config.auth_type.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  devices.[N].access_config.username.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  devices.[N].access_config.username.optional
    boolean    标识属性是否可选，默认为true
  devices.[N].access_config.username.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  devices.[N].access_config.password.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  devices.[N].access_config.password.optional
    boolean    标识属性是否可选，默认为true
  devices.[N].access_config.password.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  devices.[N].access_config.private_key.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  devices.[N].access_config.private_key.optional
    boolean    标识属性是否可选，默认为true
  devices.[N].access_config.private_key.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  devices.[N].access_config.certificate.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  devices.[N].access_config.certificate.optional
    boolean    标识属性是否可选，默认为true
  devices.[N].access_config.certificate.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  devices.[N].access_config.timeout.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  devices.[N].access_config.timeout.optional
    boolean    标识属性是否可选，默认为true
  devices.[N].access_config.timeout.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  devices.[N].property_visitors.{*}.register_type.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  devices.[N].property_visitors.{*}.register_type.optional
    boolean    标识属性是否可选，默认为true
  devices.[N].property_visitors.{*}.register_type.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  devices.[N].property_visitors.{*}.access_mode.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  devices.[N].property_visitors.{*}.access_mode.optional
    boolean    标识属性是否可选，默认为true
  devices.[N].property_visitors.{*}.access_mode.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  devices.[N].property_visitors.{*}.register_index.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  devices.[N].property_visitors.{*}.register_index.optional
    boolean    标识属性是否可选，默认为true
  devices.[N].property_visitors.{*}.register_index.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  devices.[N].property_visitors.{*}.register_num.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  devices.[N].property_visitors.{*}.register_num.optional
    boolean    标识属性是否可选，默认为true
  devices.[N].property_visitors.{*}.register_num.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  devices.[N].property_visitors.{*}.scale_index.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  devices.[N].property_visitors.{*}.scale_index.optional
    boolean    标识属性是否可选，默认为true
  devices.[N].property_visitors.{*}.scale_index.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  devices.[N].property_visitors.{*}.original_datatype.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  devices.[N].property_visitors.{*}.original_datatype.optional
    boolean    标识属性是否可选，默认为true
  devices.[N].property_visitors.{*}.original_datatype.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  devices.[N].property_visitors.{*}.expected_datatype.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  devices.[N].property_visitors.{*}.expected_datatype.optional
    boolean    标识属性是否可选，默认为true
  devices.[N].property_visitors.{*}.expected_datatype.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  devices.[N].property_visitors.{*}.is_registerswap.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  devices.[N].property_visitors.{*}.is_registerswap.optional
    boolean    标识属性是否可选，默认为true
  devices.[N].property_visitors.{*}.is_registerswap.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  devices.[N].property_visitors.{*}.is_swap.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  devices.[N].property_visitors.{*}.is_swap.optional
    boolean    标识属性是否可选，默认为true
  devices.[N].property_visitors.{*}.is_swap.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  devices.[N].property_visitors.{*}.sample_interval.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  devices.[N].property_visitors.{*}.sample_interval.optional
    boolean    标识属性是否可选，默认为true
  devices.[N].property_visitors.{*}.sample_interval.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  devices.[N].property_visitors.{*}.data_min.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  devices.[N].property_visitors.{*}.data_min.optional
    boolean    标识属性是否可选，默认为true
  devices.[N].property_visitors.{*}.data_min.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  devices.[N].property_visitors.{*}.data_max.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  devices.[N].property_visitors.{*}.data_max.optional
    boolean    标识属性是否可选，默认为true
  devices.[N].property_visitors.{*}.data_max.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  devices.[N].property_visitors.{*}.node_id.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  devices.[N].property_visitors.{*}.node_id.optional
    boolean    标识属性是否可选，默认为true
  devices.[N].property_visitors.{*}.node_id.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  devices.[N].property_visitors.{*}.browse_name.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  devices.[N].property_visitors.{*}.browse_name.optional
    boolean    标识属性是否可选，默认为true
  devices.[N].property_visitors.{*}.browse_name.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  count
    integer    满足条件的终端设备个数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "devices": [
    {
      "access_config": {},
      "access_protocol": "",
      "connection_type": "edge",
      "created_at": "2020-09-23T02:00:22.858736Z",
      "description": "",
      "id": "1398f13d-f24d-4de4-8cd3-5905db1d6d9f",
      "name": "device",
      "project_id": "05e1aef9040010e22fccc009adecb056",
      "updated_at": ""
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
