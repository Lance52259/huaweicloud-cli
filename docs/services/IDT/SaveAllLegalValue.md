# SaveAllLegalValue

saveAll

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/common/api/LegalValue/saveAll`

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
  --params.[N].category
    optional    string    body    分类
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
  --params.[N].legalValueType.clazz
    optional    string    body    类名称
  --params.[N].legalValueType.id
    optional    integer    body    ID
  --params.[N].modifier
    optional    string    body    修改人，格式为“工号+姓名”。例如：00000+张三
  --params.[N].name
    optional    string    body    名称
  --params.[N].nameEn
    optional    string    body    英文名称
  --params.[N].needSetNullAttrs.[N]
    optional    array<string>    body    设置NULL值
  --params.[N].order
    optional    integer    body    序列号
  --params.[N].rdmExtensionType
    optional    string    body    扩展类型
  --params.[N].securityLevel
    optional    string    body    安全级别
  --params.[N].tenant.clazz
    optional    string    body    类名称
  --params.[N].tenant.id
    optional    integer    body    ID
  --params.[N].value
    optional    string    body    合法值
```

## 请求示例

1. 执行 `hcloud IDT SaveAllLegalValue --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT SaveAllLegalValue --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "applicationId": "value",
    "params": [
      {
        "category": "value",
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
        "description": "value",
        "descriptionEn": "value",
        "disableFlag": true,
        "disabledTime": {
          "date": 1,
          "hours": 1,
          "minutes": 1,
          "month": 1,
          "nanos": 1,
          "seconds": 1,
          "time": 1,
          "year": 1
        },
        "enabledTime": {
          "date": 1,
          "hours": 1,
          "minutes": 1,
          "month": 1,
          "nanos": 1,
          "seconds": 1,
          "time": 1,
          "year": 1
        },
        "id": 1,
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
        "legalValueType": {
          "clazz": "value",
          "id": 1
        },
        "modifier": "value",
        "name": "value",
        "nameEn": "value",
        "needSetNullAttrs": [
          {}
        ],
        "order": 1,
        "rdmExtensionType": "value",
        "securityLevel": "value",
        "tenant": {
          "clazz": "value",
          "id": 1
        },
        "value": "value"
      }
    ]
  },
  "path": {
    "appName": "value"
  }
}
```

```bash
hcloud IDT SaveAllLegalValue --cli-profile=profileName --cli-jsonInput=request.json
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
