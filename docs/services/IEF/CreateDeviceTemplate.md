# CreateDeviceTemplate

创建一个终端设备模板

- 云服务：IEF（IEF）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/edgemgr/device-templates`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ief-instance-id
    optional    string    header    铂金版实例ID，专业版实例为空值
  --device_template.name
    required    string    body    终端设备名称，只允许中文字符、英文字母、数字、下划线、中划线，长度限制为1~64
  --device_template.access_protocol
    optional    string    body    访问协议，有如下选项：
    - userdefine：自定义协议
    - modbus：modbus协议
    - opc-ua：opc-ua协议
    默认为userdefine
  --device_template.attributes.{*}.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --device_template.attributes.{*}.optional
    optional    boolean    body    标识属性是否可选，默认为true
  --device_template.attributes.{*}.value
    optional    string    body    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --device_template.description
    optional    string    body    终端设备描述，最大长度255，不允许^ ~ # $ % & * < > ( ) [ ] { } ' " \
  --device_template.property_visitors.{*}.access_mode.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --device_template.property_visitors.{*}.access_mode.optional
    optional    boolean    body    标识属性是否可选，默认为true
  --device_template.property_visitors.{*}.access_mode.value
    optional    string    body    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --device_template.property_visitors.{*}.browse_name.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --device_template.property_visitors.{*}.browse_name.optional
    optional    boolean    body    标识属性是否可选，默认为true
  --device_template.property_visitors.{*}.browse_name.value
    optional    string    body    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --device_template.property_visitors.{*}.data_max.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --device_template.property_visitors.{*}.data_max.optional
    optional    boolean    body    标识属性是否可选，默认为true
  --device_template.property_visitors.{*}.data_max.value
    optional    string    body    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --device_template.property_visitors.{*}.data_min.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --device_template.property_visitors.{*}.data_min.optional
    optional    boolean    body    标识属性是否可选，默认为true
  --device_template.property_visitors.{*}.data_min.value
    optional    string    body    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --device_template.property_visitors.{*}.expected_datatype.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --device_template.property_visitors.{*}.expected_datatype.optional
    optional    boolean    body    标识属性是否可选，默认为true
  --device_template.property_visitors.{*}.expected_datatype.value
    optional    string    body    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --device_template.property_visitors.{*}.is_registerswap.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --device_template.property_visitors.{*}.is_registerswap.optional
    optional    boolean    body    标识属性是否可选，默认为true
  --device_template.property_visitors.{*}.is_registerswap.value
    optional    string    body    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --device_template.property_visitors.{*}.is_swap.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --device_template.property_visitors.{*}.is_swap.optional
    optional    boolean    body    标识属性是否可选，默认为true
  --device_template.property_visitors.{*}.is_swap.value
    optional    string    body    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --device_template.property_visitors.{*}.node_id.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --device_template.property_visitors.{*}.node_id.optional
    optional    boolean    body    标识属性是否可选，默认为true
  --device_template.property_visitors.{*}.node_id.value
    optional    string    body    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --device_template.property_visitors.{*}.original_datatype.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --device_template.property_visitors.{*}.original_datatype.optional
    optional    boolean    body    标识属性是否可选，默认为true
  --device_template.property_visitors.{*}.original_datatype.value
    optional    string    body    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --device_template.property_visitors.{*}.register_index.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --device_template.property_visitors.{*}.register_index.optional
    optional    boolean    body    标识属性是否可选，默认为true
  --device_template.property_visitors.{*}.register_index.value
    optional    string    body    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --device_template.property_visitors.{*}.register_num.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --device_template.property_visitors.{*}.register_num.optional
    optional    boolean    body    标识属性是否可选，默认为true
  --device_template.property_visitors.{*}.register_num.value
    optional    string    body    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --device_template.property_visitors.{*}.register_type.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --device_template.property_visitors.{*}.register_type.optional
    optional    boolean    body    标识属性是否可选，默认为true
  --device_template.property_visitors.{*}.register_type.value
    optional    string    body    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --device_template.property_visitors.{*}.sample_interval.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --device_template.property_visitors.{*}.sample_interval.optional
    optional    boolean    body    标识属性是否可选，默认为true
  --device_template.property_visitors.{*}.sample_interval.value
    optional    string    body    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --device_template.property_visitors.{*}.scale_index.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --device_template.property_visitors.{*}.scale_index.optional
    optional    boolean    body    标识属性是否可选，默认为true
  --device_template.property_visitors.{*}.scale_index.value
    optional    string    body    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --device_template.tags.key
    optional    string    body    键。最大长度36个unicode字符。
    不能为空，只能包含大小写字母，数字，中划线“-”，下划线“_”。
  --device_template.tags.value
    optional    string    body    值。每个值最大长度43个unicode字符，删除时如果value有值按照key/value删除，如果value没值，则按照key删除。
    不能为空，只能包含大小写字母，数字，中划线“-”，下划线“_”。
  --device_template.twin.{*}.excepted.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --device_template.twin.{*}.excepted.value
    optional    string    body    动态属性的初始值，最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --device_template.twin.{*}.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --device_template.twin.{*}.optional
    optional    boolean    body    动态属性的实际信息
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IEF CreateDeviceTemplate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEF CreateDeviceTemplate --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "device_template": {
      "access_protocol": "string",
      "attributes": {
        "{*}": {
          "metadata": {
            "type": "string"
          },
          "optional": true,
          "value": "string"
        }
      },
      "description": "string",
      "name": "string",
      "property_visitors": {
        "{*}": {
          "access_mode": {
            "metadata": {
              "type": "string"
            },
            "optional": true,
            "value": "string"
          },
          "browse_name": {
            "metadata": {
              "type": "string"
            },
            "optional": true,
            "value": "string"
          },
          "data_max": {
            "metadata": {
              "type": "string"
            },
            "optional": true,
            "value": "string"
          },
          "data_min": {
            "metadata": {
              "type": "string"
            },
            "optional": true,
            "value": "string"
          },
          "expected_datatype": {
            "metadata": {
              "type": "string"
            },
            "optional": true,
            "value": "string"
          },
          "is_registerswap": {
            "metadata": {
              "type": "string"
            },
            "optional": true,
            "value": "string"
          },
          "is_swap": {
            "metadata": {
              "type": "string"
            },
            "optional": true,
            "value": "string"
          },
          "node_id": {
            "metadata": {
              "type": "string"
            },
            "optional": true,
            "value": "string"
          },
          "original_datatype": {
            "metadata": {
              "type": "string"
            },
            "optional": true,
            "value": "string"
          },
          "register_index": {
            "metadata": {
              "type": "string"
            },
            "optional": true,
            "value": "string"
          },
          "register_num": {
            "metadata": {
              "type": "string"
            },
            "optional": true,
            "value": "string"
          },
          "register_type": {
            "metadata": {
              "type": "string"
            },
            "optional": true,
            "value": "string"
          },
          "sample_interval": {
            "metadata": {
              "type": "string"
            },
            "optional": true,
            "value": "string"
          },
          "scale_index": {
            "metadata": {
              "type": "string"
            },
            "optional": true,
            "value": "string"
          }
        }
      },
      "tags": {
        "key": "string",
        "value": "string"
      },
      "twin": {
        "{*}": {
          "excepted": {
            "metadata": {
              "type": "string"
            },
            "value": "string"
          },
          "metadata": {
            "type": "string"
          },
          "optional": true
        }
      }
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IEF CreateDeviceTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  device_template.id
    string    终端设备ID，只允许英文字母、数字、下划线、中划线，必须以英文字母和数字开头，长度限制为24~64之间
  device_template.name
    string    终端设备名称，只允许中文字符、英文字母、数字、下划线、中划线，长度限制为1~64
  device_template.access_protocol
    string    访问协议，有如下选项：
    - userdefine：自定义协议
    - modbus：modbus协议
    - opc-ua：opc-ua协议
    默认为userdefine
  device_template.description
    string    终端设备描述，最大长度255，不允许^ ~ # $ % & * < > ( ) [ ] { } ' " \
  device_template.attributes.{*}.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device_template.attributes.{*}.optional
    boolean    标识属性是否可选，默认为true
  device_template.attributes.{*}.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device_template.twin.{*}.excepted.value
    string    动态属性的初始值，最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device_template.twin.{*}.actual.value
    string    动态属性的初始值，最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device_template.twin.{*}.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device_template.twin.{*}.optional
    boolean    标识属性是否可选，默认为true，继承模板的属性默认为false
  device_template.project_id
    string    项目ID
  device_template.created_at
    string    创建时间
  device_template.updated_at
    string    更新时间
  device_template.property_visitors.{*}.register_type.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device_template.property_visitors.{*}.register_type.optional
    boolean    标识属性是否可选，默认为true
  device_template.property_visitors.{*}.register_type.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device_template.property_visitors.{*}.access_mode.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device_template.property_visitors.{*}.access_mode.optional
    boolean    标识属性是否可选，默认为true
  device_template.property_visitors.{*}.access_mode.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device_template.property_visitors.{*}.register_index.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device_template.property_visitors.{*}.register_index.optional
    boolean    标识属性是否可选，默认为true
  device_template.property_visitors.{*}.register_index.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device_template.property_visitors.{*}.register_num.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device_template.property_visitors.{*}.register_num.optional
    boolean    标识属性是否可选，默认为true
  device_template.property_visitors.{*}.register_num.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device_template.property_visitors.{*}.scale_index.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device_template.property_visitors.{*}.scale_index.optional
    boolean    标识属性是否可选，默认为true
  device_template.property_visitors.{*}.scale_index.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device_template.property_visitors.{*}.original_datatype.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device_template.property_visitors.{*}.original_datatype.optional
    boolean    标识属性是否可选，默认为true
  device_template.property_visitors.{*}.original_datatype.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device_template.property_visitors.{*}.expected_datatype.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device_template.property_visitors.{*}.expected_datatype.optional
    boolean    标识属性是否可选，默认为true
  device_template.property_visitors.{*}.expected_datatype.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device_template.property_visitors.{*}.is_registerswap.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device_template.property_visitors.{*}.is_registerswap.optional
    boolean    标识属性是否可选，默认为true
  device_template.property_visitors.{*}.is_registerswap.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device_template.property_visitors.{*}.is_swap.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device_template.property_visitors.{*}.is_swap.optional
    boolean    标识属性是否可选，默认为true
  device_template.property_visitors.{*}.is_swap.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device_template.property_visitors.{*}.sample_interval.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device_template.property_visitors.{*}.sample_interval.optional
    boolean    标识属性是否可选，默认为true
  device_template.property_visitors.{*}.sample_interval.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device_template.property_visitors.{*}.data_min.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device_template.property_visitors.{*}.data_min.optional
    boolean    标识属性是否可选，默认为true
  device_template.property_visitors.{*}.data_min.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device_template.property_visitors.{*}.data_max.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device_template.property_visitors.{*}.data_max.optional
    boolean    标识属性是否可选，默认为true
  device_template.property_visitors.{*}.data_max.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device_template.property_visitors.{*}.node_id.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device_template.property_visitors.{*}.node_id.optional
    boolean    标识属性是否可选，默认为true
  device_template.property_visitors.{*}.node_id.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device_template.property_visitors.{*}.browse_name.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  device_template.property_visitors.{*}.browse_name.optional
    boolean    标识属性是否可选，默认为true
  device_template.property_visitors.{*}.browse_name.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  device_template.tags.key
    string    键。最大长度36个unicode字符。
    不能为空，只能包含大小写字母，数字，中划线“-”，下划线“_”。
  device_template.tags.value
    string    值。每个值最大长度43个unicode字符，删除时如果value有值按照key/value删除，如果value没值，则按照key删除。
    不能为空，只能包含大小写字母，数字，中划线“-”，下划线“_”。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "device_template": {
    "attributes": {
      "cameraURL": {
        "metadata": {
          "type": "string"
        },
        "value": "127.0.0.1"
      }
    },
    "created_at": "2018-07-16T04:01:21.212072",
    "description": "This is a camera template",
    "id": "82952098-ec24-4643-94e6-9989174fce05",
    "name": "CameraTemplate",
    "project_id": "d16e6eb6cc0d49a0941df2f31285757a",
    "twin": {
      "runstate": {
        "expected": {
          "value": "running"
        },
        "metadata": {
          "type": "string"
        }
      }
    }
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
