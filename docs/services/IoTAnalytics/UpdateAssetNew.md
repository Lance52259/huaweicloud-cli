# UpdateAssetNew

修改资产

- 云服务：IoTAnalytics（IoTAnalytics）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/assets/{{asset_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --asset_id
    required    string    path    资产ID
  --analyses.[N].aggregate.inputs.[N].name
    optional    string    body    参数名，正则： "^[A-Za-z][A-Za-z_]{0,31}$"
  --analyses.[N].aggregate.inputs.[N].property_reference.asset_id
    optional    string    body    引用的资产ID，只有single型参数才能填写，可填写null置空
  --analyses.[N].aggregate.outputs.[N].name
    optional    string    body    输出参数名称,formulas中定义的name
  --analyses.[N].aggregate.outputs.[N].output_dynamic_asset_id
    optional    string    body    输出资产ID，填写公式动态生成资产ID，可根据入参获取资产ID，如：GetAssetId("assetmodelName1","staticPropertyName1",paramA)；修改资产时，如果output_static_asset_id为null则表示置空
  --analyses.[N].aggregate.outputs.[N].output_static_asset_id
    optional    string    body    输出资产ID，填写模型中定义的输出模型对应的某资产ID；创建资产时，如果是输出到本资产的模型，且output_static_asset_id和output_dynamic_asset_id都未配置，则后台自动配置output_static_asset_id为本资产ID；修改资产时，如果output_static_asset_id为null则表示置空
  --analyses.[N].name
    optional    string    body    分析任务名，必须是模型中已存在的
  --analyses.[N].stream.inputs.[N].name
    optional    string    body    参数名，正则： "^[A-Za-z][A-Za-z_]{0,31}$"
  --analyses.[N].stream.inputs.[N].property_reference.asset_id
    optional    string    body    引用的资产ID，只有single型参数才能填写，可填写null置空
  --analyses.[N].transform.inputs.[N].name
    optional    string    body    参数名，正则： "^[A-Za-z][A-Za-z_]{0,31}$"
  --analyses.[N].transform.inputs.[N].property_reference.asset_id
    optional    string    body    引用的资产ID，只有single型参数才能填写，可填写null置空
  --analyses.[N].transform.outputs.[N].name
    optional    string    body    输出参数名称,formulas中定义的name
  --analyses.[N].transform.outputs.[N].output_dynamic_asset_id
    optional    string    body    输出资产ID，填写公式动态生成资产ID，可根据入参获取资产ID，如：GetAssetId("assetmodelName1","staticPropertyName1",paramA)；修改资产时，如果output_static_asset_id为null则表示置空
  --analyses.[N].transform.outputs.[N].output_static_asset_id
    optional    string    body    输出资产ID，填写模型中定义的输出模型对应的某资产ID；创建资产时，如果是输出到本资产的模型，且output_static_asset_id和output_dynamic_asset_id都未配置，则后台自动配置output_static_asset_id为本资产ID；修改资产时，如果output_static_asset_id为null则表示置空
  --display_name
    optional    string    body    资产显示名称，修改资产时，""代表配置为空、null或不携带代表不修改，正则："^[\\u4E00-\\u9FA5A-Za-z0-9_@#.-]{0,64}$"
  --name
    optional    string    body    资产名称，修改资产时，null或不携带代表不修改，正则："^[a-zA-Z][a-zA-Z0-9_-]{0,63}$"
  --parent
    optional    string    body    父资产ID，根资产的父资产ID为null，修改资产时，null或不携带代表不修改
  --properties.[N].device_id
    optional    string    body    设备ID，只有measurement型属性可以填写
  --properties.[N].name
    optional    string    body    属性名称，必须是模型中已存在的
  --properties.[N].value
    optional    object    body    值，只有static型属性可以填写
```

## 请求示例

1. 执行 `hcloud IoTAnalytics UpdateAssetNew --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTAnalytics UpdateAssetNew --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "analyses": [
      {
        "aggregate": {
          "inputs": [
            {
              "name": "value",
              "property_reference": {
                "asset_id": "value"
              }
            }
          ],
          "outputs": [
            {
              "name": "value",
              "output_dynamic_asset_id": "value",
              "output_static_asset_id": "value"
            }
          ]
        },
        "name": "value",
        "stream": {
          "inputs": [
            {
              "name": "value",
              "property_reference": {
                "asset_id": "value"
              }
            }
          ]
        },
        "transform": {
          "inputs": [
            {
              "name": "value",
              "property_reference": {
                "asset_id": "value"
              }
            }
          ],
          "outputs": [
            {
              "name": "value",
              "output_dynamic_asset_id": "value",
              "output_static_asset_id": "value"
            }
          ]
        }
      }
    ],
    "display_name": "value",
    "name": "value",
    "parent": "value",
    "properties": [
      {
        "device_id": "value",
        "name": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "asset_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud IoTAnalytics UpdateAssetNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  asset_id
    string    资产ID
  asset_model_id
    string    资产模型ID
  asset_model_name
    string    资产模型名称
  name
    string    资产名称
  display_name
    string    资产显示名称
  properties.[N].device_id
    string    设备ID
  properties.[N].property_id
    string    属性ID
  properties.[N].name
    string    属性名称，正则："^[a-zA-Z0-9_]{1,64}$"
  properties.[N].display_name
    string    属性显示名称，正则："^[\\u4E00-\\u9FA5A-Za-z0-9_@#.-]{1,64}$"
  properties.[N].source_type
    string    属性类别，静态配置（static）、测量数据（measurement）、分析任务（analysis）
  properties.[N].data_schema.min
    number    integer或double类型的的最小值，当属性值超过范围时系统不予存储，integer时范围：-9223372036854775808 ~ 9223372036854775807；double时范围：-1.7976931348623157E308 ~ 1.7976931348623157E308
  properties.[N].data_schema.max
    number    integer或double类型的最大值，当属性值超过范围时系统不予存储，integer时范围：-9223372036854775808 ~ 9223372036854775807；double时范围：-1.7976931348623157E308 ~ 1.7976931348623157E308
  properties.[N].data_schema.min_length
    integer    string类型的最小长度，当属性值超过范围时系统不予存储，范围：0 ~ 4096
  properties.[N].data_schema.max_length
    integer    string类型的最大长度，当属性值超过范围时系统不予存储，范围：0 ~ 4096
  properties.[N].data_schema.data_type
    string    数据类型，字符串（string）、整数（integer）、浮点数（double）、对象（object），系统支持的对象型存储大小为1MB，超过时不予存储
  properties.[N].unit
    string    单位
  properties.[N].value
    object    静态属性的值，如：1 1.1 "value" {"name":"value"}
  properties.[N].is_tag
    boolean    属性是否为标签。资产ID、标签属性、时间戳三者组成属性数据唯一键，两条唯一键相同性数据以覆盖方式存储；一个模型中只能配置三个属性为标签，标签配置后标签不能删除，配置标签性也不能删除；只有integer、double、string类型的属性可以被配置为标签。示例：
    资产ID asset1上依次上报如下六组数据： 资产ID 属性A（标签） 属性B    属性C 时间戳 asset1 valueA_1     valueB_1  valueC_1 T1 asset1 valueA_1     valueB_2  valueC_2 T2 asset1 valueA_2     valueB_3  valueC_3 T2 asset1 valueA_2     valueB_4  valueC_4 T2 asset1              valueB_5  valueC_5 T3 asset1              valueB_6  valueC_6 T3
    根据唯一键规则最终存储为如下四组数据： 资产ID 属性A（标签） 属性B    属性C 时间戳 asset1 valueA_1     valueB_1  valueC_1 T1 asset1 valueA_1     valueB_2  valueC_2 T2 asset1 valueA_2     valueB_4  valueC_4 T2 asset1              valueB_6  valueC_6 T3
  analyses.[N].analysis_id
    string    分析任务ID
  analyses.[N].name
    string    分析任务名称
  analyses.[N].display_name
    string    分析任务显示名称
  analyses.[N].type
    string    分析任务类型，转换计算（transform）、聚合计算（aggregate）、流计算（stream）
  analyses.[N].transform.inputs.[N].name
    string    参数名
  analyses.[N].transform.inputs.[N].property_reference.type
    string    属性引用类型，引用本资产属性（this）、引用其他资产属性（single）、引用子资产属性（children）
  analyses.[N].transform.inputs.[N].property_reference.asset_model_id
    string    引用属性所属的资产模型ID，该字段仅当type为“引用其他资产属性”或“引用子资产属性”时有效；使用导入模型和导出模型接口时，该字段无效
  analyses.[N].transform.inputs.[N].property_reference.asset_model_name
    string    引用属性所属的资产模型名称，请求中携带该字段时可以不携带asset_model_id字段
  analyses.[N].transform.inputs.[N].property_reference.property_name
    string    引用属性的名称
  analyses.[N].transform.inputs.[N].property_reference.asset_id
    string    引用的资产ID，修改资产时携带null表示置空
  analyses.[N].transform.expression.formula
    string    公式，最多1024个字符(分析任务单输出场景，配合TransformModel或AggregateModel的output_property使用)
  analyses.[N].transform.expression.formulas.[N].name
    string    公式名称，不能和输入参数名重复，正则："^[A-Za-z][A-Za-z_]{0,31}$"
  analyses.[N].transform.expression.formulas.[N].formula
    string    公式，最多1024个字符
  analyses.[N].transform.output_property
    string    输出属性名(不推荐使用，待废弃，使用outputs替代)
  analyses.[N].transform.outputs.[N]
    array<string>    输出配置响应
  analyses.[N].aggregate.inputs.[N].name
    string    参数名
  analyses.[N].aggregate.inputs.[N].property_reference.type
    string    属性引用类型，引用本资产属性（this）、引用其他资产属性（single）、引用子资产属性（children）
  analyses.[N].aggregate.inputs.[N].property_reference.asset_model_id
    string    引用属性所属的资产模型ID，该字段仅当type为“引用其他资产属性”或“引用子资产属性”时有效；使用导入模型和导出模型接口时，该字段无效
  analyses.[N].aggregate.inputs.[N].property_reference.asset_model_name
    string    引用属性所属的资产模型名称，请求中携带该字段时可以不携带asset_model_id字段
  analyses.[N].aggregate.inputs.[N].property_reference.property_name
    string    引用属性的名称
  analyses.[N].aggregate.inputs.[N].property_reference.asset_id
    string    引用的资产ID，修改资产时携带null表示置空
  analyses.[N].aggregate.expression.time_range
    string    时间范围，调度时间往前的时间范围，比如1m表示调度时间往前1分钟到调度时间的时间范围，正则："1m|5m|15m|1h"
  analyses.[N].aggregate.expression.formula
    string    公式，最多1024个字符(分析任务单输出场景，配合TransformModel或AggregateModel的output_property使用)
  analyses.[N].aggregate.expression.formulas.[N].name
    string    公式名称，不能和输入参数名重复，正则："^[A-Za-z][A-Za-z_]{0,31}$"
  analyses.[N].aggregate.expression.formulas.[N].formula
    string    公式，最多1024个字符
  analyses.[N].aggregate.output_property
    string    输出属性名(不推荐使用，待废弃，使用outputs替代)
  analyses.[N].aggregate.outputs.[N]
    array<string>    输出配置响应
  analyses.[N].aggregate.schedule.period
    string    调度周期，正则： "1m|5m|15m|1h"，表示从每小时第0分0秒开始，每1m、5m、15m、1h调度
  analyses.[N].stream.inputs.[N].name
    string    参数名
  analyses.[N].stream.inputs.[N].property_reference.type
    string    属性引用类型，引用本资产属性（this）、引用其他资产属性（single）、引用子资产属性（children）
  analyses.[N].stream.inputs.[N].property_reference.asset_model_id
    string    引用属性所属的资产模型ID，该字段仅当type为“引用其他资产属性”或“引用子资产属性”时有效；使用导入模型和导出模型接口时，该字段无效
  analyses.[N].stream.inputs.[N].property_reference.asset_model_name
    string    引用属性所属的资产模型名称，请求中携带该字段时可以不携带asset_model_id字段
  analyses.[N].stream.inputs.[N].property_reference.property_name
    string    引用属性的名称
  analyses.[N].stream.inputs.[N].property_reference.asset_id
    string    引用的资产ID，修改资产时携带null表示置空
  analyses.[N].stream.job_id
    string    流计算任务ID
  analyses.[N].stream.outputs.[N].name
    string    输出参数名称，必须是接收数据类型为资产数据的实时分析作业中已定义的
  analyses.[N].stream.outputs.[N].output_property
    string    输出属性名，必须是本模型分析任务类别的属性的属性名
  root
    string    根资产ID
  parent
    string    父资产ID，根资产的父资产ID为null
  children.[N]
    array<string>    子资产ID集
  state
    string    资产状态，正常状态（ACTIVE），异常状态（INACTIVE）；只有草稿态（SKETCH）资产有此状态；资产处于异常状态的场景有：1、该资产存在未填写设备ID的测量数据类别的属性；2、该资产存在未填写静态值的静态配置类别的属性；3、该资产存在分析任务，该分析任务的输入参数存在属性引用类型为引用其他资产属性，且没有为该输入参数配置引用的其他资产的资产ID
  publish_state
    string    资产发布状态，发布中（PUBLISHING），发布完成（PUBLISHED）；只能对草稿态（SKETCH）的根资产进行发布，也只有草稿态的根资产有此字段；如果根资产从未发布过则值为null
  created_time
    string    创建时间，格式"yyyy-MM-dd'T'HH:mm:ss'Z'"
  modified_time
    string    修改时间，格式"yyyy-MM-dd'T'HH:mm:ss'Z'"
  published_time
    string    发布时间，只能对草稿态（SKETCH）的根资产进行发布，也只有草稿态的根资产有此字段；如果从未发布过则值为null；格式"yyyy-MM-dd'T'HH:mm:ss'Z'"
```

## 输出示例

### 成功响应示例（HTTP 200）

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
              "asset_id": "string",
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
            "output_dynamic_asset_id": "string",
            "output_property": "string",
            "output_static_asset_id": "string"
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
              "asset_id": "string",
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
              "asset_id": "string",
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
            "output_dynamic_asset_id": "string",
            "output_property": "string",
            "output_static_asset_id": "string"
          }
        ]
      },
      "type": "transform|aggregate|stream"
    }
  ],
  "asset_id": "string",
  "asset_model_id": "string",
  "asset_model_name": "string",
  "children": [
    "string"
  ],
  "created_time": "string",
  "display_name": "string",
  "modified_time": "string",
  "name": "string",
  "parent": "string",
  "properties": [
    {
      "data_schema": {
        "data_type": "string",
        "max": 0,
        "max_length": 0,
        "min": 0,
        "min_length": 0
      },
      "device_id": "string",
      "display_name": "string",
      "is_tag": true,
      "name": "string",
      "property_id": "string",
      "source_type": "static|measurement|analysis",
      "unit": "string",
      "value": 0
    }
  ],
  "publish_state": "PUBLISHING|PUBLISHED",
  "published_time": "string",
  "root": "string",
  "state": "ACTIVE|INACTIVE"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
