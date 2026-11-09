# SaveAllMeasuringUnit

saveAll

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/common/api/MeasuringUnit/saveAll`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --tenantId
    optional    string    header    Tenant Id
  --appName
    required    string    path    appName
  --applicationId
    optional    string    body    应用ID
  --params.[N].basicUnit
    optional    boolean    body    基本单位
  --params.[N].businessCode
    optional    string    body    业务编码
  --params.[N].conversionRate
    optional    string    body    换算率
  --params.[N].createTime.date
    optional    integer    body    -
  --params.[N].createTime.hours
    optional    integer    body    -
  --params.[N].createTime.minutes
    optional    integer    body    -
  --params.[N].createTime.month
    optional    integer    body    -
  --params.[N].createTime.nanos
    optional    integer    body    -
  --params.[N].createTime.seconds
    optional    integer    body    -
  --params.[N].createTime.time
    optional    integer    body    -
  --params.[N].createTime.year
    optional    integer    body    -
  --params.[N].creator
    optional    string    body    创建人，格式为“工号+姓名”。例如：00000+张三
  --params.[N].descriptionCn
    optional    string    body    中文描述
  --params.[N].descriptionEn
    optional    string    body    英文描述
  --params.[N].disableFlag
    optional    boolean    body    失效标识
  --params.[N].disabledTime.date
    optional    integer    body    -
  --params.[N].disabledTime.hours
    optional    integer    body    -
  --params.[N].disabledTime.minutes
    optional    integer    body    -
  --params.[N].disabledTime.month
    optional    integer    body    -
  --params.[N].disabledTime.nanos
    optional    integer    body    -
  --params.[N].disabledTime.seconds
    optional    integer    body    -
  --params.[N].disabledTime.time
    optional    integer    body    -
  --params.[N].disabledTime.year
    optional    integer    body    -
  --params.[N].enabledTime.date
    optional    integer    body    -
  --params.[N].enabledTime.hours
    optional    integer    body    -
  --params.[N].enabledTime.minutes
    optional    integer    body    -
  --params.[N].enabledTime.month
    optional    integer    body    -
  --params.[N].enabledTime.nanos
    optional    integer    body    -
  --params.[N].enabledTime.seconds
    optional    integer    body    -
  --params.[N].enabledTime.time
    optional    integer    body    -
  --params.[N].enabledTime.year
    optional    integer    body    -
  --params.[N].expirationTime.date
    optional    integer    body    -
  --params.[N].expirationTime.hours
    optional    integer    body    -
  --params.[N].expirationTime.minutes
    optional    integer    body    -
  --params.[N].expirationTime.month
    optional    integer    body    -
  --params.[N].expirationTime.nanos
    optional    integer    body    -
  --params.[N].expirationTime.seconds
    optional    integer    body    -
  --params.[N].expirationTime.time
    optional    integer    body    -
  --params.[N].expirationTime.year
    optional    integer    body    -
  --params.[N].extAttrMap
    optional    object    body    -
  --params.[N].extAttrs.[N].name
    optional    string    body    名称
  --params.[N].extAttrs.[N].value
    optional    object    body    值
  --params.[N].id
    optional    integer    body    ID
  --params.[N].lastUpdateTime.date
    optional    integer    body    -
  --params.[N].lastUpdateTime.hours
    optional    integer    body    -
  --params.[N].lastUpdateTime.minutes
    optional    integer    body    -
  --params.[N].lastUpdateTime.month
    optional    integer    body    -
  --params.[N].lastUpdateTime.nanos
    optional    integer    body    -
  --params.[N].lastUpdateTime.seconds
    optional    integer    body    -
  --params.[N].lastUpdateTime.time
    optional    integer    body    -
  --params.[N].lastUpdateTime.year
    optional    integer    body    -
  --params.[N].measuringUnitCode
    optional    string    body    计量单位编码
  --params.[N].modifier
    optional    string    body    修改人，格式为“工号+姓名”。例如：00000+张三
  --params.[N].name
    optional    string    body    名称
  --params.[N].nameEn
    optional    string    body    英文名称
  --params.[N].needSetNullAttrs.[N]
    optional    array<string>    body    设置NULL值
  --params.[N].rdmExtensionType
    optional    string    body    扩展类型
  --params.[N].tenant.clazz
    optional    string    body    类名称
  --params.[N].tenant.id
    optional    integer    body    ID
  --params.[N].unitSymbol
    optional    string    body    单位符号
  --params.[N].unitType.clazz
    optional    string    body    类名称
  --params.[N].unitType.id
    optional    integer    body    ID
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IDT SaveAllMeasuringUnit --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT SaveAllMeasuringUnit --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "applicationId": "string",
    "params": [
      {
        "basicUnit": true,
        "businessCode": "string",
        "conversionRate": "string",
        "createTime": {
          "date": 0,
          "hours": 0,
          "minutes": 0,
          "month": 0,
          "nanos": 0,
          "seconds": 0,
          "time": 0,
          "year": 0
        },
        "creator": "string",
        "descriptionCn": "string",
        "descriptionEn": "string",
        "disableFlag": false,
        "disabledTime": {
          "date": 0,
          "hours": 0,
          "minutes": 0,
          "month": 0,
          "nanos": 0,
          "seconds": 0,
          "time": 0,
          "year": 0
        },
        "enabledTime": {
          "date": 0,
          "hours": 0,
          "minutes": 0,
          "month": 0,
          "nanos": 0,
          "seconds": 0,
          "time": 0,
          "year": 0
        },
        "expirationTime": {
          "date": 0,
          "hours": 0,
          "minutes": 0,
          "month": 0,
          "nanos": 0,
          "seconds": 0,
          "time": 0,
          "year": 0
        },
        "extAttrMap": {},
        "extAttrs": [
          {
            "name": "string",
            "value": {}
          }
        ],
        "id": 0,
        "lastUpdateTime": {
          "date": 0,
          "hours": 0,
          "minutes": 0,
          "month": 0,
          "nanos": 0,
          "seconds": 0,
          "time": 0,
          "year": 0
        },
        "measuringUnitCode": "string",
        "modifier": "string",
        "name": "string",
        "nameEn": "string",
        "needSetNullAttrs": [
          {}
        ],
        "rdmExtensionType": "string",
        "tenant": {
          "clazz": "string",
          "id": 0
        },
        "unitSymbol": "string",
        "unitType": {
          "clazz": "string",
          "id": 0
        }
      }
    ]
  },
  "path": {
    "appName": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IDT SaveAllMeasuringUnit --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    integer    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
0
```
### 成功响应示例（HTTP 201）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
