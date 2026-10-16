# ShowDeviceTwin

该API用于查询终端设备孪生。

- 云服务：IEF（IEF）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/edgemgr/devices/{{device_id}}/twin`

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
    required    string    path    终端设备ID
```

## 请求示例

```bash
hcloud IEF ShowDeviceTwin --cli-profile=profileName --project_id=value --device_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  property_visitors.register_type.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  property_visitors.register_type.optional
    boolean    标识属性是否可选，默认为true
  property_visitors.register_type.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  property_visitors.access_mode.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  property_visitors.access_mode.optional
    boolean    标识属性是否可选，默认为true
  property_visitors.access_mode.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  property_visitors.register_index.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  property_visitors.register_index.optional
    boolean    标识属性是否可选，默认为true
  property_visitors.register_index.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  property_visitors.register_num.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  property_visitors.register_num.optional
    boolean    标识属性是否可选，默认为true
  property_visitors.register_num.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  property_visitors.scale_index.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  property_visitors.scale_index.optional
    boolean    标识属性是否可选，默认为true
  property_visitors.scale_index.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  property_visitors.original_datatype.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  property_visitors.original_datatype.optional
    boolean    标识属性是否可选，默认为true
  property_visitors.original_datatype.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  property_visitors.expected_datatype.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  property_visitors.expected_datatype.optional
    boolean    标识属性是否可选，默认为true
  property_visitors.expected_datatype.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  property_visitors.is_registerswap.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  property_visitors.is_registerswap.optional
    boolean    标识属性是否可选，默认为true
  property_visitors.is_registerswap.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  property_visitors.is_swap.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  property_visitors.is_swap.optional
    boolean    标识属性是否可选，默认为true
  property_visitors.is_swap.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  property_visitors.sample_interval.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  property_visitors.sample_interval.optional
    boolean    标识属性是否可选，默认为true
  property_visitors.sample_interval.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  property_visitors.data_min.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  property_visitors.data_min.optional
    boolean    标识属性是否可选，默认为true
  property_visitors.data_min.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  property_visitors.data_max.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  property_visitors.data_max.optional
    boolean    标识属性是否可选，默认为true
  property_visitors.data_max.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  property_visitors.node_id.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  property_visitors.node_id.optional
    boolean    标识属性是否可选，默认为true
  property_visitors.node_id.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  property_visitors.browse_name.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  property_visitors.browse_name.optional
    boolean    标识属性是否可选，默认为true
  property_visitors.browse_name.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  twin.excepted.value
    string    动态属性的初始值，最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  twin.actual.value
    string    动态属性的初始值，最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  twin.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  twin.optional
    boolean    标识属性是否可选，默认为true，继承模板的属性默认为false
  access_protocol
    string    访问协议，有如下选项：
    - userdefine：自定义协议
    - modbus：modbus协议
    - opc-ua：opc-ua协议
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "access_protocol": "userdefine",
  "property_visitors": {},
  "twin": {
    "devicestate": {
      "actual": {
        "metadata": {
          "timestamp": 1523514289
        },
        "value": "stop"
      },
      "expected": {
        "metadata": {
          "timestamp": 1523514289
        },
        "value": "running"
      },
      "metadata": {
        "type": "string"
      },
      "optional": true
    }
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
