# CreateAssetModel

创建资产模型

- 云服务：IoTAnalytics（IoTAnalytics）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/asset-models`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --name
    required    string    body    模型名称，正则："^[a-zA-Z][a-zA-Z0-9_-]{0,63}$"
  --analyses.[N].aggregate.expression.formula
    optional    string    body    公式，最多1024个字符(分析任务单输出场景，配合TransformModel或AggregateModel的output_property使用)
  --analyses.[N].aggregate.expression.formulas.[N].formula
    optional    string    body    公式，最多1024个字符
  --analyses.[N].aggregate.expression.formulas.[N].name
    optional    string    body    公式名称，不能和输入参数名重复，正则："^[A-Za-z][A-Za-z_]{0,31}$"
  --analyses.[N].aggregate.expression.time_range
    optional    string    body    时间范围，调度时间往前的时间范围，比如1m表示调度时间往前1分钟到调度时间的时间范围，正则："1m|5m|15m|1h"
  --analyses.[N].aggregate.inputs.[N].name
    optional    string    body    参数名称，正则："^[A-Za-z][A-Za-z_]{0,31}$"
  --analyses.[N].aggregate.inputs.[N].property_reference.asset_model_id
    optional    string    body    引用属性所属的资产模型ID，该字段仅当type为“引用其他资产属性”或“引用子资产属性”时有效；使用导入模型和导出模型接口时，该字段无效
  --analyses.[N].aggregate.inputs.[N].property_reference.asset_model_name
    optional    string    body    引用属性所属的资产模型名称，请求中携带该字段时可以不携带asset_model_id字段
  --analyses.[N].aggregate.inputs.[N].property_reference.property_name
    optional    string    body    引用属性的名称
  --analyses.[N].aggregate.inputs.[N].property_reference.type
    optional    string    body    属性引用类型，引用本资产属性（this）、引用其他资产属性（single）、引用子资产属性（children）
  --analyses.[N].aggregate.output_property
    optional    string    body    输出属性名(分析任务单输出场景，配合expression的formula使用)
  --analyses.[N].aggregate.outputs.[N].name
    optional    string    body    输出参数名称,formulas中定义的name
  --analyses.[N].aggregate.outputs.[N].output_asset_model_id
    optional    string    body    输出模型ID，如果输出到本模型可以不携带；使用导入模型和导出模型接口时，该字段无效
  --analyses.[N].aggregate.outputs.[N].output_asset_model_name
    optional    string    body    输出模型名称，请求中携带该字段时可以不携带output_asset_model_id
  --analyses.[N].aggregate.outputs.[N].output_property
    optional    string    body    输出属性名
  --analyses.[N].aggregate.schedule.period
    optional    string    body    调度周期，正则： "1m|5m|15m|1h"，表示从每小时第0分0秒开始，每1m、5m、15m、1h调度
  --analyses.[N].display_name
    optional    string    body    分析任务显示名称，正则："^[\\u4E00-\\u9FA5A-Za-z0-9_@#.-]{1,64}$"
  --analyses.[N].name
    optional    string    body    分析任务名称，正则："^[a-zA-Z][a-zA-Z0-9_]{0,63}$"
  --analyses.[N].stream.inputs.[N].name
    optional    string    body    参数名称，正则："^[A-Za-z][A-Za-z_]{0,31}$"
  --analyses.[N].stream.inputs.[N].property_reference.asset_model_id
    optional    string    body    引用属性所属的资产模型ID，该字段仅当type为“引用其他资产属性”或“引用子资产属性”时有效；使用导入模型和导出模型接口时，该字段无效
  --analyses.[N].stream.inputs.[N].property_reference.asset_model_name
    optional    string    body    引用属性所属的资产模型名称，请求中携带该字段时可以不携带asset_model_id字段
  --analyses.[N].stream.inputs.[N].property_reference.property_name
    optional    string    body    引用属性的名称
  --analyses.[N].stream.inputs.[N].property_reference.type
    optional    string    body    属性引用类型，引用本资产属性（this）、引用其他资产属性（single）、引用子资产属性（children）
  --analyses.[N].stream.job_id
    optional    string    body    实时分析作业ID
  --analyses.[N].stream.outputs.[N].name
    optional    string    body    输出参数名称，必须是接收数据类型为资产数据的实时分析作业中已定义的
  --analyses.[N].stream.outputs.[N].output_property
    optional    string    body    输出属性名，必须是本模型分析任务类别的属性的属性名
  --analyses.[N].transform.expression.formula
    optional    string    body    公式，最多1024个字符(分析任务单输出场景，配合TransformModel或AggregateModel的output_property使用)
  --analyses.[N].transform.expression.formulas.[N].formula
    optional    string    body    公式，最多1024个字符
  --analyses.[N].transform.expression.formulas.[N].name
    optional    string    body    公式名称，不能和输入参数名重复，正则："^[A-Za-z][A-Za-z_]{0,31}$"
  --analyses.[N].transform.inputs.[N].name
    optional    string    body    参数名称，正则："^[A-Za-z][A-Za-z_]{0,31}$"
  --analyses.[N].transform.inputs.[N].property_reference.asset_model_id
    optional    string    body    引用属性所属的资产模型ID，该字段仅当type为“引用其他资产属性”或“引用子资产属性”时有效；使用导入模型和导出模型接口时，该字段无效
  --analyses.[N].transform.inputs.[N].property_reference.asset_model_name
    optional    string    body    引用属性所属的资产模型名称，请求中携带该字段时可以不携带asset_model_id字段
  --analyses.[N].transform.inputs.[N].property_reference.property_name
    optional    string    body    引用属性的名称
  --analyses.[N].transform.inputs.[N].property_reference.type
    optional    string    body    属性引用类型，引用本资产属性（this）、引用其他资产属性（single）、引用子资产属性（children）
  --analyses.[N].transform.output_property
    optional    string    body    输出属性名(分析任务单输出场景，配合expression的formula使用)
  --analyses.[N].transform.outputs.[N].name
    optional    string    body    输出参数名称,formulas中定义的name
  --analyses.[N].transform.outputs.[N].output_asset_model_id
    optional    string    body    输出模型ID，如果输出到本模型可以不携带；使用导入模型和导出模型接口时，该字段无效
  --analyses.[N].transform.outputs.[N].output_asset_model_name
    optional    string    body    输出模型名称，请求中携带该字段时可以不携带output_asset_model_id
  --analyses.[N].transform.outputs.[N].output_property
    optional    string    body    输出属性名
  --analyses.[N].type
    optional    string    body    分析任务类型，转换计算（transform）、聚合计算（aggregate）、流计算（stream）
  --display_name
    optional    string    body    模型显示名称，正则："^[\\u4E00-\\u9FA5A-Za-z0-9_@#.-]{1,64}$"
  --properties.[N].data_schema.data_type
    optional    string    body    数据类型，字符串（string）、整数（integer）、浮点数（double）、对象（object），系统支持的对象型存储大小为1MB，超过时不予存储
  --properties.[N].data_schema.max
    optional    number    body    integer或double类型的最大值，当属性值超过范围时系统不予存储，integer时范围：-9223372036854775808 ~ 9223372036854775807；double时范围：-1.7976931348623157E308 ~ 1.7976931348623157E308
  --properties.[N].data_schema.max_length
    optional    integer    body    string类型的最大长度，当属性值超过范围时系统不予存储，范围：0 ~ 4096
  --properties.[N].data_schema.min
    optional    number    body    integer或double类型的的最小值，当属性值超过范围时系统不予存储，integer时范围：-9223372036854775808 ~ 9223372036854775807；double时范围：-1.7976931348623157E308 ~ 1.7976931348623157E308
  --properties.[N].data_schema.min_length
    optional    integer    body    string类型的最小长度，当属性值超过范围时系统不予存储，范围：0 ~ 4096
  --properties.[N].display_name
    optional    string    body    属性显示名称，正则："^[\\u4E00-\\u9FA5A-Za-z0-9_@#.-]{1,64}$"
  --properties.[N].is_tag
    optional    boolean    body    属性是否为标签。资产ID、标签属性、时间戳三者组成属性数据唯一键，两条唯一键相同的属性数据以覆盖方式存储；一个模型中只能配置三个属性为标签，标签配置后标签不能删除，配置标签的属性也不能删除；只有integer、double、string类型的属性可以被配置为标签。示例：
    资产ID asset1上依次上报如下六组数据： 资产ID 属性A（标签） 属性B    属性C 时间戳 asset1 valueA_1     valueB_1  valueC_1 T1 asset1 valueA_1     valueB_2  valueC_2 T2 asset1 valueA_2     valueB_3  valueC_3 T2 asset1 valueA_2     valueB_4  valueC_4 T2 asset1              valueB_5  valueC_5 T3 asset1              valueB_6  valueC_6 T3
    根据唯一键规则最终存储为如下四组数据： 资产ID 属性A（标签） 属性B    属性C 时间戳 asset1 valueA_1     valueB_1  valueC_1 T1 asset1 valueA_1     valueB_2  valueC_2 T2 asset1 valueA_2     valueB_4  valueC_4 T2 asset1              valueB_6  valueC_6 T3
  --properties.[N].name
    optional    string    body    属性名称，正则："^[a-zA-Z0-9_]{1,64}$"
  --properties.[N].source_type
    optional    string    body    属性类别，静态配置（static）、测量数据（measurement）、分析任务（analysis）
  --properties.[N].unit
    optional    string    body    单位
  --properties.[N].value
    optional    object    body    静态属性的值，如：1 1.1 "value" {"name":"value"}
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IoTAnalytics CreateAssetModel --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTAnalytics CreateAssetModel --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "analyses": [
      {
        "aggregate": {
          "expression": {
            "formula": "string",
            "formulas": [
              {
                "formula": "string",
                "name": "string"
              }
            ],
            "time_range": "string"
          },
          "inputs": [
            {
              "name": "string",
              "property_reference": {
                "asset_model_id": "string",
                "asset_model_name": "string",
                "property_name": "string",
                "type": "string"
              }
            }
          ],
          "output_property": "string",
          "outputs": [
            {
              "name": "string",
              "output_asset_model_id": "string",
              "output_asset_model_name": "string",
              "output_property": "string"
            }
          ],
          "schedule": {
            "period": "string"
          }
        },
        "display_name": "string",
        "name": "string",
        "stream": {
          "inputs": [
            {
              "name": "string",
              "property_reference": {
                "asset_model_id": "string",
                "asset_model_name": "string",
                "property_name": "string",
                "type": "string"
              }
            }
          ],
          "job_id": "string",
          "outputs": [
            {
              "name": "string",
              "output_property": "string"
            }
          ]
        },
        "transform": {
          "expression": {
            "formula": "string",
            "formulas": [
              {
                "formula": "string",
                "name": "string"
              }
            ]
          },
          "inputs": [
            {
              "name": "string",
              "property_reference": {
                "asset_model_id": "string",
                "asset_model_name": "string",
                "property_name": "string",
                "type": "string"
              }
            }
          ],
          "output_property": "string",
          "outputs": [
            {
              "name": "string",
              "output_asset_model_id": "string",
              "output_asset_model_name": "string",
              "output_property": "string"
            }
          ]
        },
        "type": "string"
      }
    ],
    "display_name": "string",
    "name": "string",
    "properties": [
      {
        "data_schema": {
          "data_type": "string",
          "max": 0,
          "max_length": 0,
          "min": 0,
          "min_length": 0
        },
        "display_name": "string",
        "is_tag": true,
        "name": "string",
        "source_type": "string",
        "unit": "string",
        "value": {}
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IoTAnalytics CreateAssetModel --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  asset_model_id
    string    模型ID
  name
    string    模型名称
  display_name
    string    模型显示名称
  properties.[N]
    array<string>    属性集
  analyses.[N]
    array<string>    分析任务集
  created_time
    string    创建时间
  modified_time
    string    修改时间
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "analyses": [
    {
      "aggregate": {
        "expression": {
          "formula": "string",
          "formulas": [
            {
              "formula": "string",
              "name": "string"
            }
          ],
          "time_range": "1m|5m|15m|1h"
        },
        "inputs": [
          {
            "name": "string",
            "property_reference": {
              "asset_model_id": "string",
              "property_name": "string",
              "type": "this|single|children"
            }
          }
        ],
        "output_property": "string",
        "outputs": [
          {
            "name": "string",
            "output_asset_model_id": "string",
            "output_property": "string"
          }
        ],
        "schedule": {
          "period": "1m|5m|15m|1h"
        }
      },
      "analysis_id": "string",
      "display_name": "string",
      "name": "string",
      "stream": {
        "inputs": [
          {
            "name": "string",
            "property_reference": {
              "asset_model_id": "string",
              "property_name": "string",
              "type": "this|single|children"
            }
          }
        ],
        "job_id": "string",
        "outputs": [
          {
            "name": "string",
            "output_property": "string"
          }
        ]
      },
      "transform": {
        "expression": {
          "formula": "string",
          "formulas": [
            {
              "formula": "string",
              "name": "string"
            }
          ]
        },
        "inputs": [
          {
            "name": "string",
            "property_reference": {
              "asset_model_id": "string",
              "property_name": "string",
              "type": "this|single|children"
            }
          }
        ],
        "output_property": "string",
        "outputs": [
          {
            "name": "string",
            "output_asset_model_id": "string",
            "output_property": "string"
          }
        ]
      },
      "type": "transform|aggregate|stream"
    }
  ],
  "asset_model_id": "string",
  "created_time": "string",
  "display_name": "string",
  "modified_time": "string",
  "name": "string",
  "properties": [
    {
      "data_schema": {
        "data_type": "string",
        "max": 0,
        "max_length": 0,
        "min": 0,
        "min_length": 0
      },
      "display_name": "string",
      "is_tag": true,
      "name": "string",
      "property_id": "string",
      "source_type": "static|measurement|analysis",
      "unit": "string",
      "value": 0
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
