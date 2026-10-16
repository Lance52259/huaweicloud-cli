# ListDeviceTemplates

查询终端设备模板列表

- 云服务：IEF（IEF）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/edgemgr/device-templates`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ief-instance-id
    optional    string    header    铂金版实例ID，专业版实例为空值
  --limit
    optional    string    query    每页显示的条目数量，取值范围1~1000，默认为1000
  --name
    optional    string    query    终端设备名称，模糊匹配
  --offset
    optional    string    query    查询的起始位置，取值范围为非负整数，默认为0
```

## 请求示例

1. 执行 `hcloud IEF ListDeviceTemplates --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEF ListDeviceTemplates --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": "value",
    "name": "value",
    "offset": "value"
  }
}
```

```bash
hcloud IEF ListDeviceTemplates --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  device_templates.[N].id
    string    终端设备ID，只允许英文字母、数字、下划线、中划线，必须以英文字母和数字开头，长度限制为24~64之间
  device_templates.[N].name
    string    终端设备名称，只允许中文字符、英文字母、数字、下划线、中划线，长度限制为1~64
  device_templates.[N].access_protocol
    string    访问协议，有如下选项：
    - userdefine：自定义协议
    - modbus：modbus协议
    - opc-ua：opc-ua协议
    默认为userdefine
  device_templates.[N].description
    string    终端设备描述，最大长度255，不允许^ ~ # $ % & * < > ( ) [ ] { } ' " \
  device_templates.[N].attributes.{*}.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device_templates.[N].attributes.{*}.optional
    boolean    标识属性是否可选，默认为true
  device_templates.[N].attributes.{*}.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device_templates.[N].twin.{*}.excepted.value
    string    动态属性的初始值，最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device_templates.[N].twin.{*}.actual.value
    string    动态属性的初始值，最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device_templates.[N].twin.{*}.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device_templates.[N].twin.{*}.optional
    boolean    标识属性是否可选，默认为true，继承模板的属性默认为false
  device_templates.[N].project_id
    string    项目ID
  device_templates.[N].created_at
    string    创建时间
  device_templates.[N].updated_at
    string    更新时间
  device_templates.[N].property_visitors.{*}.register_type.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device_templates.[N].property_visitors.{*}.register_type.optional
    boolean    标识属性是否可选，默认为true
  device_templates.[N].property_visitors.{*}.register_type.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device_templates.[N].property_visitors.{*}.access_mode.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device_templates.[N].property_visitors.{*}.access_mode.optional
    boolean    标识属性是否可选，默认为true
  device_templates.[N].property_visitors.{*}.access_mode.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device_templates.[N].property_visitors.{*}.register_index.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device_templates.[N].property_visitors.{*}.register_index.optional
    boolean    标识属性是否可选，默认为true
  device_templates.[N].property_visitors.{*}.register_index.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device_templates.[N].property_visitors.{*}.register_num.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device_templates.[N].property_visitors.{*}.register_num.optional
    boolean    标识属性是否可选，默认为true
  device_templates.[N].property_visitors.{*}.register_num.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device_templates.[N].property_visitors.{*}.scale_index.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device_templates.[N].property_visitors.{*}.scale_index.optional
    boolean    标识属性是否可选，默认为true
  device_templates.[N].property_visitors.{*}.scale_index.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device_templates.[N].property_visitors.{*}.original_datatype.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device_templates.[N].property_visitors.{*}.original_datatype.optional
    boolean    标识属性是否可选，默认为true
  device_templates.[N].property_visitors.{*}.original_datatype.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device_templates.[N].property_visitors.{*}.expected_datatype.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device_templates.[N].property_visitors.{*}.expected_datatype.optional
    boolean    标识属性是否可选，默认为true
  device_templates.[N].property_visitors.{*}.expected_datatype.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device_templates.[N].property_visitors.{*}.is_registerswap.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device_templates.[N].property_visitors.{*}.is_registerswap.optional
    boolean    标识属性是否可选，默认为true
  device_templates.[N].property_visitors.{*}.is_registerswap.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device_templates.[N].property_visitors.{*}.is_swap.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device_templates.[N].property_visitors.{*}.is_swap.optional
    boolean    标识属性是否可选，默认为true
  device_templates.[N].property_visitors.{*}.is_swap.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device_templates.[N].property_visitors.{*}.sample_interval.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device_templates.[N].property_visitors.{*}.sample_interval.optional
    boolean    标识属性是否可选，默认为true
  device_templates.[N].property_visitors.{*}.sample_interval.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device_templates.[N].property_visitors.{*}.data_min.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device_templates.[N].property_visitors.{*}.data_min.optional
    boolean    标识属性是否可选，默认为true
  device_templates.[N].property_visitors.{*}.data_min.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device_templates.[N].property_visitors.{*}.data_max.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device_templates.[N].property_visitors.{*}.data_max.optional
    boolean    标识属性是否可选，默认为true
  device_templates.[N].property_visitors.{*}.data_max.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device_templates.[N].property_visitors.{*}.node_id.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device_templates.[N].property_visitors.{*}.node_id.optional
    boolean    标识属性是否可选，默认为true
  device_templates.[N].property_visitors.{*}.node_id.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device_templates.[N].property_visitors.{*}.browse_name.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device_templates.[N].property_visitors.{*}.browse_name.optional
    boolean    标识属性是否可选，默认为true
  device_templates.[N].property_visitors.{*}.browse_name.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device_templates.[N].tags.key
    string    键。最大长度36个unicode字符。
    不能为空，只能包含大小写字母，数字，中划线“-”，下划线“_”。
  device_templates.[N].tags.value
    string    值。每个值最大长度43个unicode字符，删除时如果value有值按照key/value删除，如果value没值，则按照key删除。
    不能为空，只能包含大小写字母，数字，中划线“-”，下划线“_”。
  count
    integer    模板数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "device_templates": [
    {
      "access_protocol": "userdefine",
      "attributes": {
        "ggg": {
          "metadata": {
            "type": "string"
          },
          "optional": true,
          "value": "ggg"
        }
      },
      "created_at": "2019-10-09T00:51:11.890571+08:00",
      "description": "",
      "id": "3950b024-7716-4580-8b85-4ab4bd3eeef0",
      "name": "mmmmmmm",
      "project_id": "13b43583216e426b9dc9fad4000e9e1a",
      "property_visitors": {},
      "tags": {
        "key1": "value1"
      },
      "twin": {},
      "updated_at": null
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
