# ShowCategoryNodeInfoClassificationNode

获取分类节点属性列表

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`GET /rdm_{{appName}}_app/services/rdm/basic/api/ClassificationNode/getCategoryNodeInfo`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --tenantId
    optional    string    header    Tenant Id
  --appName
    required    string    path    appName
  --linkId
    required    string    query    连接ID
```

## 请求示例

```bash
hcloud IDT ShowCategoryNodeInfoClassificationNode --cli-profile=profileName --appName=value --linkId=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  attrs.[N].bindingAttribute
    boolean    是否是绑定属性
  attrs.[N].constraints.caseMode
    string    存储方式: 原值(DEFAULT) 大写(UPPER) 小写(LOWER)
  attrs.[N].constraints.defaultVal
    string    默认值
  attrs.[N].constraints.encryption
    boolean    值是否要被加密
  attrs.[N].constraints.enumName
    string    枚举的名称
  attrs.[N].constraints.enumValue
    string    枚举值
  attrs.[N].constraints.fileStorageType
    string    文件类型存储方式（S3/BLOB）
  attrs.[N].constraints.graphIndex
    boolean    是否图索引 是否入图
  attrs.[N].constraints.index
    boolean    是否索引
  attrs.[N].constraints.iot
    boolean    是否使用iot
  attrs.[N].constraints.isListAttribute
    integer    是否list属性
  attrs.[N].constraints.legalValueType
    string    合法值类型
  attrs.[N].constraints.length
    integer    长度
  attrs.[N].constraints.measurementName
    string    计量单位名称
  attrs.[N].constraints.measurementValue
    string    计量单位值
  attrs.[N].constraints.multiValue
    boolean    是否多值
  attrs.[N].constraints.notnull
    boolean    是否必填
  attrs.[N].constraints.precision
    integer    精度
  attrs.[N].constraints.range
    string    范围约束
  attrs.[N].constraints.readLength
    string    excel读取的长度
  attrs.[N].constraints.readRange
    string    excel读取的范围
  attrs.[N].constraints.referenceEntityNumber
    string    参考对象编码
  attrs.[N].constraints.secretLevel
    string    密级
  attrs.[N].constraints.stockInDB
    boolean    是否入库
  attrs.[N].constraints.uniqueKey
    boolean    是否唯一键
  attrs.[N].constraints.unit
    string    默认计量单位
  attrs.[N].constraints.variable
    boolean    扩展属性使用
  attrs.[N].createTime.date
    integer    -
  attrs.[N].createTime.day
    integer    -
  attrs.[N].createTime.hours
    integer    -
  attrs.[N].createTime.minutes
    integer    -
  attrs.[N].createTime.month
    integer    -
  attrs.[N].createTime.nanos
    integer    -
  attrs.[N].createTime.seconds
    integer    -
  attrs.[N].createTime.time
    integer    -
  attrs.[N].createTime.timezoneOffset
    integer    -
  attrs.[N].createTime.year
    integer    -
  attrs.[N].createVersion
    string    记录在哪个版本创建的
  attrs.[N].damAttributeName
    string    属性引用DAM的逻辑实体属性名称
  attrs.[N].damAttributeNumber
    string    属性引用DAM的逻辑实体属性编码
  attrs.[N].damDataStandardNumber
    string    属性引用的DAM数据标准的编码
  attrs.[N].description
    string    描述
  attrs.[N].descriptionEn
    string    英文描述
  attrs.[N].disabled
    boolean    是否失效
  attrs.[N].enumDefaultValueId
    string    枚举默认值ID
  attrs.[N].enumName
    string    枚举的名称
  attrs.[N].enumTypeId
    string    枚举类型ID
  attrs.[N].enumVal
    string    枚举的值
  attrs.[N].enumValue
    object    枚举类型 默认值 对应的枚举详情的json 给数据实例使用
  attrs.[N].eosTime
    string    EOS时间
  attrs.[N].extendAttr
    boolean    -
  attrs.[N].extendedInformation
    string    扩展信息
  attrs.[N].holderId
    string    模型ID
  attrs.[N].holderNameEn
    string    模型英文名称
  attrs.[N].id
    string    ID
  attrs.[N].idStandardNumber
    string    参考属性id数据标准
  attrs.[N].inherit
    boolean    是否被继承
  attrs.[N].isExtensionAttribute
    integer    是否扩展属性
  attrs.[N].isMasterAttribute
    integer    mv模型中的组合类型区分(1:master;0:version;2:branch)
  attrs.[N].isUse
    integer    是否在使用
  attrs.[N].measuringUnitId
    string    计量单位ID
  attrs.[N].measuringUnitName
    string    计量单位类型
  attrs.[N].measuringUnitValue
    string    计量单位
  attrs.[N].name
    string    名称
  attrs.[N].nameEn
    string    英文名称
  attrs.[N].order
    integer    排序
  attrs.[N].readOnly
    boolean    是否只读
  attrs.[N].selfHolderId
    string    自持者键值
  attrs.[N].tenantName
    string    租户名称
  attrs.[N].type
    string    类型
  attrs.[N].typeStandardNumber
    string    参考属性type数据标准
  attrs.[N].unitTypeId
    string    单元类型ID
  groups.[N].attributes.[N]
    array<object>    属性
  groups.[N].name
    string    名字
  groups.[N].nameEn
    string    英文名称
  groups.[N].order
    integer    排序
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "attrs": [
    {
      "bindingAttribute": true,
      "constraints": {
        "caseMode": "DEFAULT",
        "defaultVal": "string",
        "encryption": true,
        "enumName": "string",
        "enumValue": "string",
        "fileStorageType": "string",
        "graphIndex": true,
        "index": true,
        "iot": true,
        "isListAttribute": 0,
        "legalValueType": "string",
        "length": 0,
        "measurementName": "string",
        "measurementValue": "string",
        "multiValue": true,
        "notnull": true,
        "precision": 0,
        "range": "string",
        "readLength": "string",
        "readRange": "string",
        "referenceEntityNumber": "string",
        "secretLevel": "string",
        "stockInDB": true,
        "uniqueKey": true,
        "unit": "string",
        "variable": true
      },
      "createTime": {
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
      "createVersion": "string",
      "damAttributeName": "string",
      "damAttributeNumber": "string",
      "damDataStandardNumber": "string",
      "description": "string",
      "descriptionEn": "string",
      "disabled": true,
      "enumDefaultValueId": "string",
      "enumName": "string",
      "enumTypeId": "string",
      "enumVal": "string",
      "enumValue": {},
      "eosTime": "string",
      "extendAttr": true,
      "extendedInformation": "string",
      "holderId": "string",
      "holderNameEn": "string",
      "id": "string",
      "idStandardNumber": "string",
      "inherit": true,
      "isExtensionAttribute": 0,
      "isMasterAttribute": 0,
      "isUse": 0,
      "measuringUnitId": "string",
      "measuringUnitName": "string",
      "measuringUnitValue": "string",
      "name": "string",
      "nameEn": "string",
      "order": 0,
      "readOnly": true,
      "selfHolderId": "string",
      "tenantName": "string",
      "type": "BOOLEAN",
      "typeStandardNumber": "string",
      "unitTypeId": "string"
    }
  ],
  "groups": [
    {
      "attributes": [
        {}
      ],
      "name": "string",
      "nameEn": "string",
      "order": 0
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
