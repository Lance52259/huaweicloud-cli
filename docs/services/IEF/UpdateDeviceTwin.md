# UpdateDeviceTwin

该API用于更新终端设备孪生。

- 云服务：IEF（IEF）
- 接口版本：v1
- 请求方式：`PUT /v2/{{project_id}}/edgemgr/devices/{{device_id}}/twin`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ief-instance-id
    optional    string    header    铂金版实例ID，专业版实例为空值
  --device_id
    required    string    path    设备ID
  --property_visitors.{*}.access_mode.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --property_visitors.{*}.access_mode.optional
    optional    boolean    body    标识属性是否可选，默认为true
  --property_visitors.{*}.access_mode.value
    optional    string    body    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --property_visitors.{*}.browse_name.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --property_visitors.{*}.browse_name.optional
    optional    boolean    body    标识属性是否可选，默认为true
  --property_visitors.{*}.browse_name.value
    optional    string    body    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --property_visitors.{*}.data_max.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --property_visitors.{*}.data_max.optional
    optional    boolean    body    标识属性是否可选，默认为true
  --property_visitors.{*}.data_max.value
    optional    string    body    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --property_visitors.{*}.data_min.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --property_visitors.{*}.data_min.optional
    optional    boolean    body    标识属性是否可选，默认为true
  --property_visitors.{*}.data_min.value
    optional    string    body    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --property_visitors.{*}.expected_datatype.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --property_visitors.{*}.expected_datatype.optional
    optional    boolean    body    标识属性是否可选，默认为true
  --property_visitors.{*}.expected_datatype.value
    optional    string    body    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --property_visitors.{*}.is_registerswap.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --property_visitors.{*}.is_registerswap.optional
    optional    boolean    body    标识属性是否可选，默认为true
  --property_visitors.{*}.is_registerswap.value
    optional    string    body    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --property_visitors.{*}.is_swap.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --property_visitors.{*}.is_swap.optional
    optional    boolean    body    标识属性是否可选，默认为true
  --property_visitors.{*}.is_swap.value
    optional    string    body    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --property_visitors.{*}.node_id.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --property_visitors.{*}.node_id.optional
    optional    boolean    body    标识属性是否可选，默认为true
  --property_visitors.{*}.node_id.value
    optional    string    body    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --property_visitors.{*}.original_datatype.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --property_visitors.{*}.original_datatype.optional
    optional    boolean    body    标识属性是否可选，默认为true
  --property_visitors.{*}.original_datatype.value
    optional    string    body    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --property_visitors.{*}.register_index.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --property_visitors.{*}.register_index.optional
    optional    boolean    body    标识属性是否可选，默认为true
  --property_visitors.{*}.register_index.value
    optional    string    body    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --property_visitors.{*}.register_num.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --property_visitors.{*}.register_num.optional
    optional    boolean    body    标识属性是否可选，默认为true
  --property_visitors.{*}.register_num.value
    optional    string    body    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --property_visitors.{*}.register_type.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --property_visitors.{*}.register_type.optional
    optional    boolean    body    标识属性是否可选，默认为true
  --property_visitors.{*}.register_type.value
    optional    string    body    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --property_visitors.{*}.sample_interval.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --property_visitors.{*}.sample_interval.optional
    optional    boolean    body    标识属性是否可选，默认为true
  --property_visitors.{*}.sample_interval.value
    optional    string    body    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --property_visitors.{*}.scale_index.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --property_visitors.{*}.scale_index.optional
    optional    boolean    body    标识属性是否可选，默认为true
  --property_visitors.{*}.scale_index.value
    optional    string    body    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --twin.{*}.excepted.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --twin.{*}.excepted.value
    optional    string    body    动态属性的初始值，最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  --twin.{*}.metadata.type
    optional    string    body    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  --twin.{*}.optional
    optional    boolean    body    动态属性的实际信息
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IEF UpdateDeviceTwin --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEF UpdateDeviceTwin --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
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
  },
  "path": {
    "device_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IEF UpdateDeviceTwin --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  property_visitors.{*}.register_type.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  property_visitors.{*}.register_type.optional
    boolean    标识属性是否可选，默认为true
  property_visitors.{*}.register_type.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  property_visitors.{*}.access_mode.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  property_visitors.{*}.access_mode.optional
    boolean    标识属性是否可选，默认为true
  property_visitors.{*}.access_mode.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  property_visitors.{*}.register_index.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  property_visitors.{*}.register_index.optional
    boolean    标识属性是否可选，默认为true
  property_visitors.{*}.register_index.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  property_visitors.{*}.register_num.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  property_visitors.{*}.register_num.optional
    boolean    标识属性是否可选，默认为true
  property_visitors.{*}.register_num.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  property_visitors.{*}.scale_index.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  property_visitors.{*}.scale_index.optional
    boolean    标识属性是否可选，默认为true
  property_visitors.{*}.scale_index.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  property_visitors.{*}.original_datatype.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  property_visitors.{*}.original_datatype.optional
    boolean    标识属性是否可选，默认为true
  property_visitors.{*}.original_datatype.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  property_visitors.{*}.expected_datatype.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  property_visitors.{*}.expected_datatype.optional
    boolean    标识属性是否可选，默认为true
  property_visitors.{*}.expected_datatype.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  property_visitors.{*}.is_registerswap.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  property_visitors.{*}.is_registerswap.optional
    boolean    标识属性是否可选，默认为true
  property_visitors.{*}.is_registerswap.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  property_visitors.{*}.is_swap.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  property_visitors.{*}.is_swap.optional
    boolean    标识属性是否可选，默认为true
  property_visitors.{*}.is_swap.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  property_visitors.{*}.sample_interval.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  property_visitors.{*}.sample_interval.optional
    boolean    标识属性是否可选，默认为true
  property_visitors.{*}.sample_interval.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  property_visitors.{*}.data_min.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  property_visitors.{*}.data_min.optional
    boolean    标识属性是否可选，默认为true
  property_visitors.{*}.data_min.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  property_visitors.{*}.data_max.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  property_visitors.{*}.data_max.optional
    boolean    标识属性是否可选，默认为true
  property_visitors.{*}.data_max.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  property_visitors.{*}.node_id.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  property_visitors.{*}.node_id.optional
    boolean    标识属性是否可选，默认为true
  property_visitors.{*}.node_id.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  property_visitors.{*}.browse_name.value
    string    value 最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  property_visitors.{*}.browse_name.optional
    boolean    标识属性是否可选，默认为true
  property_visitors.{*}.browse_name.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  twin.{*}.excepted.value
    string    动态属性的初始值，最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  twin.{*}.actual.value
    string    动态属性的初始值，最大长度512，value允许英文字母、数字、下划线、中划线、点、逗号、冒号、/、@、+、?、^、=、%、&、~、#、!、*
  twin.{*}.metadata.type
    string    属性类型标识，string|int|float|boolean（boolean类型为true或false），默认为string
  twin.{*}.optional
    boolean    标识属性是否可选，默认为true，继承模板的属性默认为false
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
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
