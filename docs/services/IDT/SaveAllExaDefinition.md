# SaveAllExaDefinition

saveAll

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/common/api/EXADefinition/saveAll`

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
  --params.[N].businessCode
    optional    string    body    编码
  --params.[N].category
    optional    string    body    属性分类
  --params.[N].compose
    optional    boolean    body    是否组合关系
  --params.[N].constraint
    optional    string    body    属性约束集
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
  --params.[N].description
    optional    string    body    描述
  --params.[N].descriptionEn
    optional    string    body    英文描述
  --params.[N].disableFlag
    optional    boolean    body    失效标识
  --params.[N].enumDefaultValueNameEn
    optional    string    body    枚举默认值的英文名称
  --params.[N].enumNameEn
    optional    string    body    枚举类型的英文名称
  --params.[N].extendedInformation
    optional    string    body    扩展信息
  --params.[N].id
    optional    integer    body    ID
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
  --params.[N].measuringUnit.clazz
    optional    string    body    类名称
  --params.[N].measuringUnit.id
    optional    integer    body    ID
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
  --params.[N].referenceId
    optional    integer    body    参考对象ID
  --params.[N].referenceNameEn
    optional    string    body    参考对象英文名
  --params.[N].referenceType
    optional    string    body    参考对象类型
  --params.[N].securityLevel
    optional    string    body    安全级别
  --params.[N].tenant.clazz
    optional    string    body    类名称
  --params.[N].tenant.id
    optional    integer    body    ID
  --params.[N].type
    optional    string    body    属性类型
  --params.[N].unitType.clazz
    optional    string    body    类名称
  --params.[N].unitType.id
    optional    integer    body    ID
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IDT SaveAllExaDefinition --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT SaveAllExaDefinition --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "applicationId": "string",
    "params": [
      {
        "businessCode": "string",
        "category": "string",
        "compose": true,
        "constraint": "string",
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
        "description": "string",
        "descriptionEn": "string",
        "disableFlag": false,
        "enumDefaultValueNameEn": "string",
        "enumNameEn": "string",
        "extendedInformation": "string",
        "id": 0,
        "kiaguid": "string",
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
        "measuringUnit": {
          "clazz": "string",
          "id": 0
        },
        "modifier": "string",
        "name": "string",
        "nameEn": "string",
        "needSetNullAttrs": [
          {}
        ],
        "rdmExtensionType": "string",
        "referenceId": 0,
        "referenceNameEn": "string",
        "referenceType": "string",
        "securityLevel": "string",
        "tenant": {
          "clazz": "string",
          "id": 0
        },
        "type": "string",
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
hcloud IDT SaveAllExaDefinition --cli-profile=profileName --cli-jsonInput=request.json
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
