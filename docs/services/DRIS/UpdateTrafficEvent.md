# UpdateTrafficEvent

修改长期交通事件

- 云服务：DRIS（DRIS）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/traffic-events/{{event_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Domain-Id
    required    string    header    **参数说明**：租户ID，内部使用。
  --Instance-Id
    optional    string    header    "**参数说明**：实例ID。dris物理实例的唯一标识。获取方法参见[获取Instance-Id](https://support.huaweicloud.com/api-v2x/v2x_04_0030.html)。
    
    **取值范围**：仅支持数字，小写字母和横杠（-）的组合，长度36。"
  --event_id
    required    string    path    **参数说明**：事件ID，创建事件后获得。方法参见 [新增交通事件](https://support.huaweicloud.com/api-v2x/v2x_04_0048.html)。
  --area_code
    optional    integer    body    **参数说明**：区域码，参考[区域码查询](http://xzqh.mca.gov.cn/map)。
  --end_time
    optional    string    body    **参数说明**：结束时间。
    
    格式：yyyy-MM-dd''T''HH:mm:ss''Z''。
    
    例如 2020-09-01T01:37:01Z。
  --event_class
    optional    string    body    **参数说明**：事件类型，参照附录[《国标交通事件及标志列表》](https://support.huaweicloud.com/api-v2x/v2x_04_0101.html)文件。当填写event_type时，event_class为必选。
  --event_confidence
    optional    integer    body    **参数说明**：事件可信度。
  --event_description
    optional    string    body    **参数说明**：事件描述。支持英文字母、数字、下划线、斜杠、中文及中文常用字符：。 ？ ！ ， 、 ； ： “ ”
  --event_level
    optional    integer    body    **参数说明**：事件优先级，0-7越大优先级越高。
  --event_params.{*}
    optional    string    body    **参数说明**：事件附加信息。
    
    事件类型为如下数据时生效：
    
    - 道路最高限：必选，设置最高限速（整数值）km/h
    
    - 道路最低限速：必选，设置最低限速（整数值）km/h
    
    - 建议速度：必选，建议速度（整数值）km/h
    
    - 急弯路：可选，建议最高限速（整数值）km/h
    
    - 雨：可选，请输入1~4：1-细雨，2-小雨，3-中雨，4-大雨
    
    - 雪：可选，请输入1~4：1-小雪，2-中雪，3-大雪，4-暴雪
    
    - 风：可选，设置风速值（整数值）km/h
    
    - 雾：可选，请输入1或2：1-薄雾，2-浓雾
    
    - 路面湿滑：可选，设置湿滑系数（0~1）
    
    - 路面结冰：可选，请设置冰层厚度（整数值）mm
    
    建议填写方式为：user_defined_param1: "xx"
  --event_position.lat
    optional    number    body    **参数说明**：定义纬度数值，北纬为正，南纬为负，单位°，精度小数点后7位。
  --event_position.lon
    optional    number    body    **参数说明**：定义经度数值。东经为正，西经为负，单位°，精度小数点后7位。
  --event_position_name
    optional    string    body    **参数说明**：事件所在位置。
  --event_source_id
    optional    string    body    **参数说明**：事件来源的ID，由用户自定义。
  --event_source_type
    optional    string    body    **参数说明**：事件来源类型列表,支持事件来源。
    
    **取值范围**：
    
    - unknown：未知数据
    
    - police：警方数据
    
    - government：政府数据
    
    - meteorological：气象数据
    
    - internet：互联网数据
    
    - detection：检测器检测到的数据
    
    - v2xServer：平台上报数据
    
    - rsu：RSU上报数据
    
    - obu：车载终端上报数据
  --event_type
    optional    integer    body    **参数说明**：事件类型，参照附录[《国标交通事件及标志列表》](https://support.huaweicloud.com/api-v2x/v2x_04_0101.html)文件。
  --note
    optional    string    body    **参数说明**：备注。
  --reference_paths.[N].active_path.[N].lat
    optional    number    body    **参数说明**：定义纬度数值，北纬为正，南纬为负，单位°，精度小数点后7位。
  --reference_paths.[N].active_path.[N].lon
    optional    number    body    **参数说明**：定义经度数值。东经为正，西经为负，单位°，精度小数点后7位。
  --reference_paths.[N].path_radius
    optional    integer    body    **参数说明**：事件的影响区域半径，可选，单位为分米。用半径表示影响区域边界离中心线的垂直距离，反映该区域的宽度以覆盖实际路段。
  --start_time
    optional    string    body    **参数说明**：开始时间。
    
    格式：yyyy-MM-dd''T''HH:mm:ss''Z''。
    
    例如 2020-09-01T01:37:01Z。
```

## 请求示例

1. 执行 `hcloud DRIS UpdateTrafficEvent --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRIS UpdateTrafficEvent --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "area_code": 1,
    "end_time": "value",
    "event_class": "value",
    "event_confidence": 1,
    "event_description": "value",
    "event_level": 1,
    "event_params": {
      "{*}": "value"
    },
    "event_position": {
      "lat": 1,
      "lon": 1
    },
    "event_position_name": "value",
    "event_source_id": "value",
    "event_source_type": "value",
    "event_type": 1,
    "note": "value",
    "reference_paths": [
      {
        "active_path": [
          {
            "lat": 1,
            "lon": 1
          }
        ],
        "path_radius": 1
      }
    ],
    "start_time": "value"
  },
  "path": {
    "event_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DRIS UpdateTrafficEvent --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    **参数说明**：事件状态。
    
    **取值范围**：
    
    - Invalid：为过期事件，事件结束时间（end_time）在当前时间之前。
    
    - Active：为活动事件，事件开始时间（start_time）在当前时间之前，并且事件结束时间（end_time）在当前时间之后。
    
    - Future：为未来事件，事件开始时间（start_time）在当前时间之前。
  event_id
    string    **参数说明**：事件ID，创建事件后获得。方法参见 [新增交通事件](https://support.huaweicloud.com/api-v2x/v2x_04_0048.html)。
  event_source_type
    string    **参数说明**：事件来源类型列表,支持事件来源。
    
    **取值范围**：
    
    - unknown：未知数据
    
    - police：警方数据
    
    - government：政府数据
    
    - meteorological：气象数据
    
    - internet：互联网数据
    
    - detection：检测器检测到的数据
    
    - v2xServer：平台上报数据
    
    - rsu：RSU上报数据
    
    - obu：车载终端上报数据
  event_source_id
    string    **参数说明**：事件来源的ID，由用户自定义。
  event_class
    string    **参数说明**：事件类型，参照附录[《国标交通事件及标志列表》](https://support.huaweicloud.com/api-v2x/v2x_04_0101.html)文件。当填写event_type时，event_class为必选。
  event_type
    integer    **参数说明**：事件类型，参照附录[《国标交通事件及标志列表》](https://support.huaweicloud.com/api-v2x/v2x_04_0101.html)文件。
  area_code
    integer    **参数说明**：区域码，参考[区域码查询](http://xzqh.mca.gov.cn/map)。
  event_level
    integer    **参数说明**：事件优先级，0-7越大优先级越高。
  event_params.{*}
    string    **参数说明**：事件附加信息。
    
    事件类型为如下数据时生效：
    
    - 道路最高限：必选，设置最高限速（整数值）km/h
    
    - 道路最低限速：必选，设置最低限速（整数值）km/h
    
    - 建议速度：必选，建议速度（整数值）km/h
    
    - 急弯路：可选，建议最高限速（整数值）km/h
    
    - 雨：可选，请输入1~4：1-细雨，2-小雨，3-中雨，4-大雨
    
    - 雪：可选，请输入1~4：1-小雪，2-中雪，3-大雪，4-暴雪
    
    - 风：可选，设置风速值（整数值）km/h
    
    - 雾：可选，请输入1或2：1-薄雾，2-浓雾
    
    - 路面湿滑：可选，设置湿滑系数（0~1）
    
    - 路面结冰：可选，请设置冰层厚度（整数值）mm
    
    建议填写方式为：user_defined_param1: "xx"
  event_position.lat
    number    **参数说明**：定义纬度数值，北纬为正，南纬为负，单位°，精度小数点后7位。
  event_position.lon
    number    **参数说明**：定义经度数值。东经为正，西经为负，单位°，精度小数点后7位。
  event_description
    string    **参数说明**：事件描述。支持英文字母、数字、下划线、斜杠、中文及中文常用字符：。 ？ ！ ， 、 ； ： “ ”
  reference_paths.[N].active_path.[N].lat
    number    **参数说明**：定义纬度数值，北纬为正，南纬为负，单位°，精度小数点后7位。
  reference_paths.[N].active_path.[N].lon
    number    **参数说明**：定义经度数值。东经为正，西经为负，单位°，精度小数点后7位。
  reference_paths.[N].path_radius
    integer    **参数说明**：事件的影响区域半径，可选，单位为分米。用半径表示影响区域边界离中心线的垂直距离，反映该区域的宽度以覆盖实际路段。
  event_position_name
    string    **参数说明**：事件所在位置。
  start_time
    string    **参数说明**：开始时间。
    
    格式：yyyy-MM-dd''T''HH:mm:ss''Z''。
    
    例如 2020-09-01T01:37:01Z。
  end_time
    string    **参数说明**：结束时间。
    
    格式：yyyy-MM-dd''T''HH:mm:ss''Z''。
    
    例如 2020-09-01T01:37:01Z。
  note
    string    **参数说明**：备注。
  event_confidence
    integer    **参数说明**：事件可信度。
  created_time
    string    '**参数说明**：创建时间。
    
    格式：yyyy-MM-dd''T''HH:mm:ss''Z''。
    
    例如 2020-09-01T01:37:01Z。
  last_modified_time
    string    **参数说明**：最后修改的时间。
    
    格式：yyyy-MM-dd''T''HH:mm:ss''Z''。
    
    例如 2020-09-01T01:37:01Z。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "area_code": 440330,
  "end_time": "2021-12-23T08:32:51.618Z",
  "event_class": "AbnormalVehicle",
  "event_description": "qCSYD6jdXBLlm65GB9TguIV1ra80Mc0k",
  "event_id": "bdd0da88-a22c-4259-8679-947b772512a3",
  "event_level": 0,
  "event_params": {
    "additionalProp1": "50"
  },
  "event_position": {
    "lat": 22.123456,
    "lon": 114.123456
  },
  "event_position_name": "F4(V2X 办公区域) ",
  "event_source_id": 301,
  "event_source_type": "v2xServer",
  "event_type": 903,
  "note": "note",
  "reference_paths": [
    {
      "active_path": [
        {
          "lat": 22.123456,
          "lon": 114.123456
        },
        {
          "lat": 23.123456,
          "lon": 115.123456
        }
      ],
      "path_radius": 1000
    }
  ],
  "start_time": "2021-12-23T08:32:51.618Z",
  "status": "Active"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
