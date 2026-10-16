# SaveAllDimensionBaseAttr

saveAll

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/common/api/DimensionBaseAttr/saveAll`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --tenantId
    optional    string    header    Tenant Id
  --appName
    required    string    path    appName
  --applicationId
    optional    string    body    应用ID
  --params.[N].appAliasName
    optional    string    body    维度所属应用别名
  --params.[N].appId
    optional    string    body    维度所属应用id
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
  --params.[N].dataModelName
    optional    string    body    维度模型
  --params.[N].dataModelNumber
    optional    string    body    维度模型编码
  --params.[N].description
    optional    string    body    描述
  --params.[N].dimensionAttrId
    optional    string    body    维度属性主键
  --params.[N].dimensionAttrIdType
    optional    string    body    维度属性主键类型
  --params.[N].dimensionAttrName
    optional    string    body    维度属性中文名称
  --params.[N].dimensionAttrNameEn
    optional    string    body    维度属性英文名称
  --params.[N].dimensionAttrNameEnType
    optional    string    body    维度属性英文名称类型
  --params.[N].dimensionAttrNameType
    optional    string    body    维度属性中文名称类型
  --params.[N].dimensionAttrParentId
    optional    string    body    维度属性父项ID
  --params.[N].dimensionAttrParentIdType
    optional    string    body    维度属性父项ID类型
  --params.[N].dimensionModelDescription
    optional    string    body    维度中文描述
  --params.[N].dimensionModelDescriptionEn
    optional    string    body    维度英文描述
  --params.[N].dimensionModelName
    optional    string    body    维度中文名称
  --params.[N].dimensionModelNameEn
    optional    string    body    维度英文名称
  --params.[N].extAttrMap
    optional    object    body    -
  --params.[N].extAttrs.[N].name
    optional    string    body    名称
  --params.[N].extAttrs.[N].value
    optional    object    body    值
  --params.[N].id
    optional    integer    body    ID
  --params.[N].innerCode
    optional    string    body    innerCode
  --params.[N].kiaguid
    optional    string    body    KIA密级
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
  --params.[N].modifier
    optional    string    body    修改人，格式为“工号+姓名”。例如：00000+张三
  --params.[N].name
    optional    string    body    名称
  --params.[N].needSetNullAttrs.[N]
    optional    array<string>    body    设置NULL值
  --params.[N].rdmExtensionType
    optional    string    body    扩展类型
  --params.[N].securityLevel
    optional    string    body    安全级别
  --params.[N].tenant.clazz
    optional    string    body    类名称
  --params.[N].tenant.id
    optional    integer    body    ID
```

## 请求示例

1. 执行 `hcloud IDT SaveAllDimensionBaseAttr --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT SaveAllDimensionBaseAttr --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "applicationId": "value",
    "params": [
      {
        "appAliasName": "value",
        "appId": "value",
        "createTime": {
          "date": 1,
          "hours": 1,
          "minutes": 1,
          "month": 1,
          "nanos": 1,
          "seconds": 1,
          "time": 1,
          "year": 1
        },
        "creator": "value",
        "dataModelName": "value",
        "dataModelNumber": "value",
        "description": "value",
        "dimensionAttrId": "value",
        "dimensionAttrIdType": "value",
        "dimensionAttrName": "value",
        "dimensionAttrNameEn": "value",
        "dimensionAttrNameEnType": "value",
        "dimensionAttrNameType": "value",
        "dimensionAttrParentId": "value",
        "dimensionAttrParentIdType": "value",
        "dimensionModelDescription": "value",
        "dimensionModelDescriptionEn": "value",
        "dimensionModelName": "value",
        "dimensionModelNameEn": "value",
        "extAttrMap": "value",
        "extAttrs": [
          {
            "name": "value",
            "value": "value"
          }
        ],
        "id": 1,
        "innerCode": "value",
        "kiaguid": "value",
        "lastUpdateTime": {
          "date": 1,
          "hours": 1,
          "minutes": 1,
          "month": 1,
          "nanos": 1,
          "seconds": 1,
          "time": 1,
          "year": 1
        },
        "modifier": "value",
        "name": "value",
        "needSetNullAttrs": [
          {}
        ],
        "rdmExtensionType": "value",
        "securityLevel": "value",
        "tenant": {
          "clazz": "value",
          "id": 1
        }
      }
    ]
  },
  "path": {
    "appName": "value"
  }
}
```

```bash
hcloud IDT SaveAllDimensionBaseAttr --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
