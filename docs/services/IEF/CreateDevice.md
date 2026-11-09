# CreateDevice

注册终端设备。

- 云服务：IEF（IEF）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/edgemgr/devices`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ief-instance-id
    optional    string    header    铂金版实例ID，专业版实例为空值
  --device.name
    required    string    body    终端设备名称，只允许中文字符、英文字母、数字、下划线、中划线，长度限制为1~64
  --device.access_config.auth_type.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --device.access_config.auth_type.optional
    optional    boolean    body    标识属性是否可选，默认为true
  --device.access_config.auth_type.value
    optional    string    body    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --device.access_config.baud_rate.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --device.access_config.baud_rate.optional
    optional    boolean    body    标识属性是否可选，默认为true
  --device.access_config.baud_rate.value
    optional    string    body    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --device.access_config.certificate.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --device.access_config.certificate.optional
    optional    boolean    body    标识属性是否可选，默认为true
  --device.access_config.certificate.value
    optional    string    body    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --device.access_config.data_bits.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --device.access_config.data_bits.optional
    optional    boolean    body    标识属性是否可选，默认为true
  --device.access_config.data_bits.value
    optional    string    body    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --device.access_config.ip.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --device.access_config.ip.optional
    optional    boolean    body    标识属性是否可选，默认为true
  --device.access_config.ip.value
    optional    string    body    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --device.access_config.parity_bits.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --device.access_config.parity_bits.optional
    optional    boolean    body    标识属性是否可选，默认为true
  --device.access_config.parity_bits.value
    optional    string    body    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --device.access_config.password.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --device.access_config.password.optional
    optional    boolean    body    标识属性是否可选，默认为true
  --device.access_config.password.value
    optional    string    body    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --device.access_config.port.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --device.access_config.port.optional
    optional    boolean    body    标识属性是否可选，默认为true
  --device.access_config.port.value
    optional    string    body    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --device.access_config.private_key.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --device.access_config.private_key.optional
    optional    boolean    body    标识属性是否可选，默认为true
  --device.access_config.private_key.value
    optional    string    body    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --device.access_config.protocol_name.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --device.access_config.protocol_name.optional
    optional    boolean    body    标识属性是否可选，默认为true
  --device.access_config.protocol_name.value
    optional    string    body    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --device.access_config.protocol_type.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --device.access_config.protocol_type.optional
    optional    boolean    body    标识属性是否可选，默认为true
  --device.access_config.protocol_type.value
    optional    string    body    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --device.access_config.sec_mode.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --device.access_config.sec_mode.optional
    optional    boolean    body    标识属性是否可选，默认为true
  --device.access_config.sec_mode.value
    optional    string    body    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --device.access_config.sec_policy.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --device.access_config.sec_policy.optional
    optional    boolean    body    标识属性是否可选，默认为true
  --device.access_config.sec_policy.value
    optional    string    body    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --device.access_config.serial_port.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --device.access_config.serial_port.optional
    optional    boolean    body    标识属性是否可选，默认为true
  --device.access_config.serial_port.value
    optional    string    body    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --device.access_config.slave_id.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --device.access_config.slave_id.optional
    optional    boolean    body    标识属性是否可选，默认为true
  --device.access_config.slave_id.value
    optional    string    body    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --device.access_config.stop_bits.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --device.access_config.stop_bits.optional
    optional    boolean    body    标识属性是否可选，默认为true
  --device.access_config.stop_bits.value
    optional    string    body    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --device.access_config.timeout.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --device.access_config.timeout.optional
    optional    boolean    body    标识属性是否可选，默认为true
  --device.access_config.timeout.value
    optional    string    body    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --device.access_config.url.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --device.access_config.url.optional
    optional    boolean    body    标识属性是否可选，默认为true
  --device.access_config.url.value
    optional    string    body    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --device.access_config.username.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --device.access_config.username.optional
    optional    boolean    body    标识属性是否可选，默认为true
  --device.access_config.username.value
    optional    string    body    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --device.access_protocol
    optional    string    body    访问协议，有如下选项：
    - userdefine：自定义协议
    - modbus：modbus协议
    - opc-ua：opc-ua协议
    默认为userdefine
  --device.attributes.{*}.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --device.attributes.{*}.optional
    optional    boolean    body    标识属性是否可选，默认为true
  --device.attributes.{*}.value
    optional    string    body    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --device.connection_type
    optional    string    body    连接类型，默认为edge
  --device.description
    optional    string    body    终端设备描述，最大长度255，不允许^ ~ # $ % & * < > ( ) [ ] { } ' " \
  --device.id
    optional    string    body    终端设备ID，只允许英文字母、数字、下划线、中划线，必须以英文字母和数字开头，长度限制为24~64之间
  --device.property_visitors.{*}.access_mode.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --device.property_visitors.{*}.access_mode.optional
    optional    boolean    body    标识属性是否可选，默认为true
  --device.property_visitors.{*}.access_mode.value
    optional    string    body    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --device.property_visitors.{*}.browse_name.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --device.property_visitors.{*}.browse_name.optional
    optional    boolean    body    标识属性是否可选，默认为true
  --device.property_visitors.{*}.browse_name.value
    optional    string    body    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --device.property_visitors.{*}.data_max.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --device.property_visitors.{*}.data_max.optional
    optional    boolean    body    标识属性是否可选，默认为true
  --device.property_visitors.{*}.data_max.value
    optional    string    body    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --device.property_visitors.{*}.data_min.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --device.property_visitors.{*}.data_min.optional
    optional    boolean    body    标识属性是否可选，默认为true
  --device.property_visitors.{*}.data_min.value
    optional    string    body    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --device.property_visitors.{*}.expected_datatype.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --device.property_visitors.{*}.expected_datatype.optional
    optional    boolean    body    标识属性是否可选，默认为true
  --device.property_visitors.{*}.expected_datatype.value
    optional    string    body    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --device.property_visitors.{*}.is_registerswap.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --device.property_visitors.{*}.is_registerswap.optional
    optional    boolean    body    标识属性是否可选，默认为true
  --device.property_visitors.{*}.is_registerswap.value
    optional    string    body    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --device.property_visitors.{*}.is_swap.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --device.property_visitors.{*}.is_swap.optional
    optional    boolean    body    标识属性是否可选，默认为true
  --device.property_visitors.{*}.is_swap.value
    optional    string    body    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --device.property_visitors.{*}.node_id.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --device.property_visitors.{*}.node_id.optional
    optional    boolean    body    标识属性是否可选，默认为true
  --device.property_visitors.{*}.node_id.value
    optional    string    body    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --device.property_visitors.{*}.original_datatype.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --device.property_visitors.{*}.original_datatype.optional
    optional    boolean    body    标识属性是否可选，默认为true
  --device.property_visitors.{*}.original_datatype.value
    optional    string    body    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --device.property_visitors.{*}.register_index.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --device.property_visitors.{*}.register_index.optional
    optional    boolean    body    标识属性是否可选，默认为true
  --device.property_visitors.{*}.register_index.value
    optional    string    body    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --device.property_visitors.{*}.register_num.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --device.property_visitors.{*}.register_num.optional
    optional    boolean    body    标识属性是否可选，默认为true
  --device.property_visitors.{*}.register_num.value
    optional    string    body    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --device.property_visitors.{*}.register_type.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --device.property_visitors.{*}.register_type.optional
    optional    boolean    body    标识属性是否可选，默认为true
  --device.property_visitors.{*}.register_type.value
    optional    string    body    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --device.property_visitors.{*}.sample_interval.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --device.property_visitors.{*}.sample_interval.optional
    optional    boolean    body    标识属性是否可选，默认为true
  --device.property_visitors.{*}.sample_interval.value
    optional    string    body    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --device.property_visitors.{*}.scale_index.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --device.property_visitors.{*}.scale_index.optional
    optional    boolean    body    标识属性是否可选，默认为true
  --device.property_visitors.{*}.scale_index.value
    optional    string    body    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --device.twin.{*}.excepted.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --device.twin.{*}.excepted.value
    optional    string    body    动态属性的初始值，最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --device.twin.{*}.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --device.twin.{*}.optional
    optional    boolean    body    动态属性的实际信息
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IEF CreateDevice --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEF CreateDevice --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "device": {
      "access_config": {
        "auth_type": {
          "metadata": {
            "type": "string"
          },
          "optional": true,
          "value": "string"
        },
        "baud_rate": {
          "metadata": {
            "type": "string"
          },
          "optional": true,
          "value": "string"
        },
        "certificate": {
          "metadata": {
            "type": "string"
          },
          "optional": true,
          "value": "string"
        },
        "data_bits": {
          "metadata": {
            "type": "string"
          },
          "optional": true,
          "value": "string"
        },
        "ip": {
          "metadata": {
            "type": "string"
          },
          "optional": true,
          "value": "string"
        },
        "parity_bits": {
          "metadata": {
            "type": "string"
          },
          "optional": true,
          "value": "string"
        },
        "password": {
          "metadata": {
            "type": "string"
          },
          "optional": true,
          "value": "string"
        },
        "port": {
          "metadata": {
            "type": "string"
          },
          "optional": true,
          "value": "string"
        },
        "private_key": {
          "metadata": {
            "type": "string"
          },
          "optional": true,
          "value": "string"
        },
        "protocol_name": {
          "metadata": {
            "type": "string"
          },
          "optional": true,
          "value": "string"
        },
        "protocol_type": {
          "metadata": {
            "type": "string"
          },
          "optional": true,
          "value": "string"
        },
        "sec_mode": {
          "metadata": {
            "type": "string"
          },
          "optional": true,
          "value": "string"
        },
        "sec_policy": {
          "metadata": {
            "type": "string"
          },
          "optional": true,
          "value": "string"
        },
        "serial_port": {
          "metadata": {
            "type": "string"
          },
          "optional": true,
          "value": "string"
        },
        "slave_id": {
          "metadata": {
            "type": "string"
          },
          "optional": true,
          "value": "string"
        },
        "stop_bits": {
          "metadata": {
            "type": "string"
          },
          "optional": true,
          "value": "string"
        },
        "timeout": {
          "metadata": {
            "type": "string"
          },
          "optional": true,
          "value": "string"
        },
        "url": {
          "metadata": {
            "type": "string"
          },
          "optional": true,
          "value": "string"
        },
        "username": {
          "metadata": {
            "type": "string"
          },
          "optional": true,
          "value": "string"
        }
      },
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
      "connection_type": "string",
      "description": "string",
      "id": "string",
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
hcloud IEF CreateDevice --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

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

### 成功响应示例（HTTP 201）

```json
{
  "device": {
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
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
