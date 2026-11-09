# ListExtendedAttributeReferedExaDefinition

根据入参查询对象的被分类节点引用详情

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/basic/api/EXADefinition/queryExtendedAttributeRefered`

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
  --params.id
    optional    integer    body    ID
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IDT ListExtendedAttributeReferedExaDefinition --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT ListExtendedAttributeReferedExaDefinition --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "applicationId": "string",
    "params": {
      "id": 0
    }
  },
  "path": {
    "appName": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IDT ListExtendedAttributeReferedExaDefinition --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  categorynodeInfo.[N].businessCode
    string    业务编码
  categorynodeInfo.[N].description
    string    中文描述
  categorynodeInfo.[N].descriptionEn
    string    英文描述
  categorynodeInfo.[N].disableFlag
    boolean    是否生效
  categorynodeInfo.[N].entityNumber
    string    实体编码
  categorynodeInfo.[N].id
    integer    ID
  categorynodeInfo.[N].lastUpdateTime.date
    integer    -
  categorynodeInfo.[N].lastUpdateTime.day
    integer    -
  categorynodeInfo.[N].lastUpdateTime.hours
    integer    -
  categorynodeInfo.[N].lastUpdateTime.minutes
    integer    -
  categorynodeInfo.[N].lastUpdateTime.month
    integer    -
  categorynodeInfo.[N].lastUpdateTime.nanos
    integer    -
  categorynodeInfo.[N].lastUpdateTime.seconds
    integer    -
  categorynodeInfo.[N].lastUpdateTime.time
    integer    -
  categorynodeInfo.[N].lastUpdateTime.timezoneOffset
    integer    -
  categorynodeInfo.[N].lastUpdateTime.year
    integer    -
  categorynodeInfo.[N].modifier
    string    更新者
  categorynodeInfo.[N].name
    string    中文名称
  categorynodeInfo.[N].nameEn
    string    英文名称
  modelInfo.[N].description
    string    中文描述
  modelInfo.[N].descriptionEn
    string    英文描述
  modelInfo.[N].entityNumber
    string    模型项编码
  modelInfo.[N].modifier
    string    更新人
  modelInfo.[N].name
    string    中文名称
  modelInfo.[N].nameEn
    string    英文名称
  modelInfo.[N].updateTime.date
    integer    -
  modelInfo.[N].updateTime.day
    integer    -
  modelInfo.[N].updateTime.hours
    integer    -
  modelInfo.[N].updateTime.minutes
    integer    -
  modelInfo.[N].updateTime.month
    integer    -
  modelInfo.[N].updateTime.nanos
    integer    -
  modelInfo.[N].updateTime.seconds
    integer    -
  modelInfo.[N].updateTime.time
    integer    -
  modelInfo.[N].updateTime.timezoneOffset
    integer    -
  modelInfo.[N].updateTime.year
    integer    -
  relationInfo.[N].description
    string    中文描述
  relationInfo.[N].descriptionEn
    string    英文描述
  relationInfo.[N].entityNumber
    string    模型项编码
  relationInfo.[N].modifier
    string    更新人
  relationInfo.[N].name
    string    中文名称
  relationInfo.[N].nameEn
    string    英文名称
  relationInfo.[N].updateTime.date
    integer    -
  relationInfo.[N].updateTime.day
    integer    -
  relationInfo.[N].updateTime.hours
    integer    -
  relationInfo.[N].updateTime.minutes
    integer    -
  relationInfo.[N].updateTime.month
    integer    -
  relationInfo.[N].updateTime.nanos
    integer    -
  relationInfo.[N].updateTime.seconds
    integer    -
  relationInfo.[N].updateTime.time
    integer    -
  relationInfo.[N].updateTime.timezoneOffset
    integer    -
  relationInfo.[N].updateTime.year
    integer    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "categorynodeInfo": [
    {
      "businessCode": "string",
      "description": "string",
      "descriptionEn": "string",
      "disableFlag": true,
      "entityNumber": "string",
      "id": 0,
      "lastUpdateTime": {
        "date": 0,
        "day": 0,
        "hours": 0,
        "minutes": 0,
        "month": 0,
        "nanos": 0,
        "seconds": 0,
        "time": 0,
        "timezoneOffset": 0,
        "year": 0
      },
      "modifier": "string",
      "name": "string",
      "nameEn": "string"
    }
  ],
  "modelInfo": [
    {
      "description": "string",
      "descriptionEn": "string",
      "entityNumber": "string",
      "modifier": "string",
      "name": "string",
      "nameEn": "string",
      "updateTime": {
        "date": 0,
        "day": 0,
        "hours": 0,
        "minutes": 0,
        "month": 0,
        "nanos": 0,
        "seconds": 0,
        "time": 0,
        "timezoneOffset": 0,
        "year": 0
      }
    }
  ],
  "relationInfo": [
    {
      "description": "string",
      "descriptionEn": "string",
      "entityNumber": "string",
      "modifier": "string",
      "name": "string",
      "nameEn": "string",
      "updateTime": {
        "date": 0,
        "day": 0,
        "hours": 0,
        "minutes": 0,
        "month": 0,
        "nanos": 0,
        "seconds": 0,
        "time": 0,
        "timezoneOffset": 0,
        "year": 0
      }
    }
  ]
}
```
### 成功响应示例（HTTP 201）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
