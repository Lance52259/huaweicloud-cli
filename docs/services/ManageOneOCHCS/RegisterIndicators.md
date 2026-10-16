# RegisterIndicators

性能模型注册

- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`PUT /rest/performance/v2/classes/{{className}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --className
    required    string    path    资源类型标识。云服务以CLOUD_开头，物理资源以SYS_开头，只支持大写字母和下划线。新增资源需和注册资源模型保持一致，原始资源类型扩展参考性能指标统一模型表的资源类型列。（表格以最终资料发布版本为准）。
  --extraCondition.name
    optional    string    body    过滤资源字段。
  --extraCondition.value.[N]
    optional    array<string>    body    过滤值。
  --extraParam.classNameEN
    optional    string    body    资源类型英文--高阶云服务用。
  --extraParam.classNameZH
    optional    string    body    资源类型中文--高阶云服务用。
  --extraParam.cmdbType
    optional    string    body    对应cmdb名称
  --indicators.[N].alarms.[N].alarmGroupId
    optional    string    body    告警分组。
  --indicators.[N].alarms.[N].alarmId
    optional    string    body    告警ID。
  --indicators.[N].alarms.[N].alarmSeverity
    optional    string    body    告警级别。
  --indicators.[N].alarms.[N].clearExpression
    optional    string    body    清除条件。
  --indicators.[N].alarms.[N].clearTimes
    optional    integer    body    清除次数。
  --indicators.[N].alarms.[N].trigExpression
    optional    string    body    触发条件。
  --indicators.[N].alarms.[N].trigTimes
    optional    integer    body    触发次数。
  --indicators.[N].dataType
    optional    string    body    数据类型。
  --indicators.[N].dataUnit
    optional    string    body    数据单位。
  --indicators.[N].description.enUs
    optional    string    body    指标英文描述。
  --indicators.[N].description.zhCn
    optional    string    body    指标中文描述。
  --indicators.[N].displayName.enUs
    optional    string    body    指标英文描述。
  --indicators.[N].displayName.zhCn
    optional    string    body    指标中文描述。
  --indicators.[N].id
    optional    integer    body    指标Id
  --indicators.[N].impactDesc.enUs
    optional    string    body    可用性指标的英文国际化
  --indicators.[N].impactDesc.zhCn
    optional    string    body    可用性指标的中文国际化
  --indicators.[N].indicatorGroupId
    optional    integer    body    指标分组Id
  --indicators.[N].isHidden
    optional    boolean    body    是否在报表/大屏隐藏该指标。
  --indicators.[N].isKeyMetric
    optional    boolean    body    是否关键指标
  --indicators.[N].isSLI
    optional    boolean    body    是否为可用性指标
  --indicators.[N].isSupportAlarm
    optional    boolean    body    是否支持告警
  --indicators.[N].name
    optional    string    body    指标名称。
  --indicators.[N].valet
    optional    string    body    用性指标的类别，枚举：capacity\availability\latency\error\ticket
  --namespace
    optional    string    body    命名空间
  --resourceCondition
    optional    string    body    过滤条件扩展能力
  --system.alias
    optional    string    body    网元名称。
  --system.ipaddress
    optional    string    body    IP地址。
  --system.name
    optional    string    body    网元唯一标识。
  --system.product_name
    optional    string    body    产品名称。
  --system.product_patch_version.[N]
    optional    array<string>    body    补丁版本。
  --system.product_version
    optional    string    body    软件版本。
  --system.sub_system_infos.[N].alias
    optional    string    body    下级网元名称。
  --system.sub_system_infos.[N].ipaddress
    optional    string    body    下级IP地址。
  --system.sub_system_infos.[N].name
    optional    string    body    下级网元标识。
  --system.sub_system_infos.[N].product_name
    optional    string    body    下级网元产品名称。
  --system.sub_system_infos.[N].product_patch_version.[N]
    optional    array<string>    body    下级网元补丁版本。
  --system.sub_system_infos.[N].product_version
    optional    string    body    下级软件版本。
```

## 请求示例

1. 执行 `hcloud ManageOneOCHCS RegisterIndicators --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS RegisterIndicators --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "extraCondition": {
      "name": "value",
      "value": [
        {}
      ]
    },
    "extraParam": {
      "classNameEN": "value",
      "classNameZH": "value",
      "cmdbType": "value"
    },
    "indicators": [
      {
        "alarms": [
          {
            "alarmGroupId": "value",
            "alarmId": "value",
            "alarmSeverity": "value",
            "clearExpression": "value",
            "clearTimes": 1,
            "trigExpression": "value",
            "trigTimes": 1
          }
        ],
        "dataType": "value",
        "dataUnit": "value",
        "description": {
          "enUs": "value",
          "zhCn": "value"
        },
        "displayName": {
          "enUs": "value",
          "zhCn": "value"
        },
        "id": 1,
        "impactDesc": {
          "enUs": "value",
          "zhCn": "value"
        },
        "indicatorGroupId": 1,
        "isHidden": true,
        "isKeyMetric": true,
        "isSLI": true,
        "isSupportAlarm": true,
        "name": "value",
        "valet": "value"
      }
    ],
    "namespace": "value",
    "resourceCondition": "value",
    "system": {
      "alias": "value",
      "ipaddress": "value",
      "name": "value",
      "product_name": "value",
      "product_patch_version": [
        {}
      ],
      "product_version": "value",
      "sub_system_infos": [
        {
          "alias": "value",
          "ipaddress": "value",
          "name": "value",
          "product_name": "value",
          "product_patch_version": [
            {}
          ],
          "product_version": "value"
        }
      ]
    }
  },
  "path": {
    "className": "value"
  }
}
```

```bash
hcloud ManageOneOCHCS RegisterIndicators --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "errorMsg": ""
}
```

## 常见错误码

该云服务暂无内置错误码数据。
