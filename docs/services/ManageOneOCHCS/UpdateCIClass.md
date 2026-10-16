# UpdateCIClass

创建的资源类型必须属于某一非顶级资源分类

**接口SLA：**

|SLA项|定义|
|-----|-----|
|请求成功率| ≥ 99%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|30 次/分钟|
|TP50请求时延|3500 ms|
|TP99.9请求时延|7000 ms|


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`PUT /rest/cmdb/v1/classes`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --category
    required    string    body    资源所属资源分类的key。
  --displayName.en_US
    required    string    body    英文信息
  --displayName.zh_CN
    required    string    body    中文信息
  --name
    required    string    body    资源类型标识，最大长度32，不能以数字开头。
  --attrs.[N].decimalDigit
    optional    integer    body    小数位数，当属性类型为float、double时有效，取值范围[0,5]，默认值0。
  --attrs.[N].defaultValue
    optional    string    body    属性默认值，约束：最大长度100。
  --attrs.[N].dimensionType
    optional    string    body    分析维度，对资源进行分析时该字段的维度，默认值null,长度不超过64
  --attrs.[N].displayName.en_US
    optional    string    body    英文信息
  --attrs.[N].displayName.zh_CN
    optional    string    body    中文信息
  --attrs.[N].enumInfo.[N].category
    optional    string    body    对枚举值进行分类，默认值null，最大长度64。
  --attrs.[N].enumInfo.[N].en_US
    optional    string    body    枚举值英文描述，最大长度128。
  --attrs.[N].enumInfo.[N].value
    optional    string    body    枚举值，最大长度64。
  --attrs.[N].enumInfo.[N].zh_CN
    optional    string    body    枚举值中文描述，最大长度128。
  --attrs.[N].length
    optional    integer    body    当属性类型为string时，该字段有效，默认值0。
  --attrs.[N].maxValue
    optional    string    body    最大值，当属性类型为float、double、int、long时有效。
  --attrs.[N].minValue
    optional    string    body    最小值，当属性类型为float、double、int、long时有效。
  --attrs.[N].name
    optional    string    body    属性名称，约束：只能包含数字、字母、下划线，且只能以字母或下划线开头，最大长度30。
  --attrs.[N].preset
    optional    boolean    body    是否预置属性。
  --attrs.[N].regExpress
    optional    string    body    正则表达式(预留字段，暂不支持)，用于校验属性值，当属性类型为string时有效。
  --attrs.[N].type
    optional    string    body    属性类型，包括int、string、float、boolean、long、double。
  --attrs.[N].unique
    optional    boolean    body    属性值是否惟一，默认值false。
  --attrs.[N].unit
    optional    string    body    属性单位。
  --attrs.[N].writeable
    optional    boolean    body    属性值是否可修改，默认值false。
  --description.en_US
    optional    string    body    英文信息
  --description.zh_CN
    optional    string    body    中文信息
  --icon
    optional    string    body    资源类型的svg图标，最大长度8000。
  --preset
    optional    boolean    body    是否预置模型，创建时不需要。
  --showModel
    optional    boolean    body    资源类型是否支持展示。
  --supportPerformance
    optional    boolean    body    资源类型是否支持性能。
  --topCategory
    optional    string    body    资源所属资源分类的top key。
```

## 请求示例

1. 执行 `hcloud ManageOneOCHCS UpdateCIClass --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS UpdateCIClass --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "attrs": [
      {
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
      }
    ],
    "category": "value",
    "description": {
      "en_US": "value",
      "zh_CN": "value"
    },
    "displayName": {
      "en_US": "value",
      "zh_CN": "value"
    },
    "icon": "value",
    "name": "value",
    "preset": true,
    "showModel": true,
    "supportPerformance": true,
    "topCategory": "value"
  }
}
```

```bash
hcloud ManageOneOCHCS UpdateCIClass --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务暂无内置错误码数据。
