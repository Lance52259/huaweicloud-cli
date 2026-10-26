# AddAttributeOld

新增资源类型属性。该接口不建议使用，请使用PUT https://accessip:port/rest/cmdb/v1/classes/SYS_DataCenter/attrs

**接口SLA：**

|SLA项|定义|
|-----|-----|
|请求成功率| ≥ 99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|5 tps|
|TP50请求时延|1000 ms|
|TP99.9请求时延|2000 ms|


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/cmdb/v1/classes/{{className}}/attrs`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --className
    required    string    path    资源类型名称。
  --displayName.en_US
    required    string    body    英文信息
  --displayName.zh_CN
    required    string    body    中文信息
  --name
    required    string    body    属性名称，约束：只能包含数字、字母、下划线，且只能以字母或下划线开头，最大长度30。
  --type
    required    string    body    属性类型，包括int、string、float、boolean、long、double。
  --decimalDigit
    optional    integer    body    小数位数，当属性类型为float、double时有效，取值范围[0,5]，默认值0。
  --defaultValue
    optional    string    body    属性默认值，约束：最大长度100。
  --dimensionType
    optional    string    body    分析维度，对资源进行分析时该字段的维度，默认值null,长度不超过64
  --enumInfo.[N].category
    optional    string    body    对枚举值进行分类，默认值null，最大长度64。
  --enumInfo.[N].en_US
    optional    string    body    枚举值英文描述，最大长度128。
  --enumInfo.[N].value
    optional    string    body    枚举值，最大长度64。
  --enumInfo.[N].zh_CN
    optional    string    body    枚举值中文描述，最大长度128。
  --length
    optional    integer    body    当属性类型为string时，该字段有效，默认值0。
  --maxValue
    optional    string    body    最大值，当属性类型为float、double、int、long时有效。
  --minValue
    optional    string    body    最小值，当属性类型为float、double、int、long时有效。
  --preset
    optional    boolean    body    是否预置属性。
  --regExpress
    optional    string    body    正则表达式(预留字段，暂不支持)，用于校验属性值，当属性类型为string时有效。
  --unique
    optional    boolean    body    属性值是否惟一，默认值false。
  --unit
    optional    string    body    属性单位。
  --writeable
    optional    boolean    body    属性值是否可修改，默认值false。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneOCHCS AddAttributeOld --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS AddAttributeOld --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "decimalDigit": 1,
    "defaultValue": "value",
    "dimensionType": "value",
    "displayName": {
      "en_US": "value",
      "zh_CN": "value"
    },
    "enumInfo": [
      {
        "category": "value",
        "en_US": "value",
        "value": "value",
        "zh_CN": "value"
      }
    ],
    "length": 1,
    "maxValue": "value",
    "minValue": "value",
    "name": "value",
    "preset": true,
    "regExpress": "value",
    "type": "value",
    "unique": true,
    "unit": "value",
    "writeable": true
  },
  "path": {
    "className": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneOCHCS AddAttributeOld --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务暂无内置错误码数据。
