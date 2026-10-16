# SaveAllLifecycleTemplate

saveAll

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/common/api/LifecycleTemplate/saveAll`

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
  --params.[N].branch.createTime.date
    optional    integer    body    -
  --params.[N].branch.createTime.hours
    optional    integer    body    -
  --params.[N].branch.createTime.minutes
    optional    integer    body    -
  --params.[N].branch.createTime.month
    optional    integer    body    -
  --params.[N].branch.createTime.nanos
    optional    integer    body    -
  --params.[N].branch.createTime.seconds
    optional    integer    body    -
  --params.[N].branch.createTime.time
    optional    integer    body    -
  --params.[N].branch.createTime.year
    optional    integer    body    -
  --params.[N].branch.creator
    optional    string    body    创建人，格式为“工号+姓名”。例如：00000+张三
  --params.[N].branch.id
    optional    integer    body    ID
  --params.[N].branch.lastUpdateTime.date
    optional    integer    body    -
  --params.[N].branch.lastUpdateTime.hours
    optional    integer    body    -
  --params.[N].branch.lastUpdateTime.minutes
    optional    integer    body    -
  --params.[N].branch.lastUpdateTime.month
    optional    integer    body    -
  --params.[N].branch.lastUpdateTime.nanos
    optional    integer    body    -
  --params.[N].branch.lastUpdateTime.seconds
    optional    integer    body    -
  --params.[N].branch.lastUpdateTime.time
    optional    integer    body    -
  --params.[N].branch.lastUpdateTime.year
    optional    integer    body    -
  --params.[N].branch.modifier
    optional    string    body    修改人，格式为“工号+姓名”。例如：00000+张三
  --params.[N].branch.needSetNullAttrs.[N]
    optional    array<string>    body    设置NULL值
  --params.[N].branch.rdmExtensionType
    optional    string    body    扩展类型
  --params.[N].branch.tenant.clazz
    optional    string    body    类名称
  --params.[N].branch.tenant.id
    optional    integer    body    ID
  --params.[N].checkOutTime.date
    optional    integer    body    -
  --params.[N].checkOutTime.hours
    optional    integer    body    -
  --params.[N].checkOutTime.minutes
    optional    integer    body    -
  --params.[N].checkOutTime.month
    optional    integer    body    -
  --params.[N].checkOutTime.nanos
    optional    integer    body    -
  --params.[N].checkOutTime.seconds
    optional    integer    body    -
  --params.[N].checkOutTime.time
    optional    integer    body    -
  --params.[N].checkOutTime.year
    optional    integer    body    -
  --params.[N].checkOutUserName
    optional    string    body    检出人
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
  --params.[N].extAttrMap
    optional    object    body    -
  --params.[N].extAttrs.[N].name
    optional    string    body    名称
  --params.[N].extAttrs.[N].value
    optional    object    body    值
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
  --params.[N].master.businessCode
    optional    string    body    编码
  --params.[N].master.category
    optional    string    body    分类
  --params.[N].master.createTime.date
    optional    integer    body    -
  --params.[N].master.createTime.hours
    optional    integer    body    -
  --params.[N].master.createTime.minutes
    optional    integer    body    -
  --params.[N].master.createTime.month
    optional    integer    body    -
  --params.[N].master.createTime.nanos
    optional    integer    body    -
  --params.[N].master.createTime.seconds
    optional    integer    body    -
  --params.[N].master.createTime.time
    optional    integer    body    -
  --params.[N].master.createTime.year
    optional    integer    body    -
  --params.[N].master.creator
    optional    string    body    创建人，格式为“工号+姓名”。例如：00000+张三
  --params.[N].master.disableFlag
    optional    boolean    body    失效标识
  --params.[N].master.disabledTime.date
    optional    integer    body    -
  --params.[N].master.disabledTime.hours
    optional    integer    body    -
  --params.[N].master.disabledTime.minutes
    optional    integer    body    -
  --params.[N].master.disabledTime.month
    optional    integer    body    -
  --params.[N].master.disabledTime.nanos
    optional    integer    body    -
  --params.[N].master.disabledTime.seconds
    optional    integer    body    -
  --params.[N].master.disabledTime.time
    optional    integer    body    -
  --params.[N].master.disabledTime.year
    optional    integer    body    -
  --params.[N].master.enabledTime.date
    optional    integer    body    -
  --params.[N].master.enabledTime.hours
    optional    integer    body    -
  --params.[N].master.enabledTime.minutes
    optional    integer    body    -
  --params.[N].master.enabledTime.month
    optional    integer    body    -
  --params.[N].master.enabledTime.nanos
    optional    integer    body    -
  --params.[N].master.enabledTime.seconds
    optional    integer    body    -
  --params.[N].master.enabledTime.time
    optional    integer    body    -
  --params.[N].master.enabledTime.year
    optional    integer    body    -
  --params.[N].master.id
    optional    integer    body    ID
  --params.[N].master.lastUpdateTime.date
    optional    integer    body    -
  --params.[N].master.lastUpdateTime.hours
    optional    integer    body    -
  --params.[N].master.lastUpdateTime.minutes
    optional    integer    body    -
  --params.[N].master.lastUpdateTime.month
    optional    integer    body    -
  --params.[N].master.lastUpdateTime.nanos
    optional    integer    body    -
  --params.[N].master.lastUpdateTime.seconds
    optional    integer    body    -
  --params.[N].master.lastUpdateTime.time
    optional    integer    body    -
  --params.[N].master.lastUpdateTime.year
    optional    integer    body    -
  --params.[N].master.modifier
    optional    string    body    修改人，格式为“工号+姓名”。例如：00000+张三
  --params.[N].master.name
    optional    string    body    名称
  --params.[N].master.nameEn
    optional    string    body    英文名称
  --params.[N].master.needSetNullAttrs.[N]
    optional    array<string>    body    设置NULL值
  --params.[N].master.rdmExtensionType
    optional    string    body    扩展类型
  --params.[N].master.tenant.clazz
    optional    string    body    类名称
  --params.[N].master.tenant.id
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
  --params.[N].reserved.[N]
    optional    array<object>    body    保留字段
  --params.[N].securityLevel
    optional    string    body    安全级别
  --params.[N].tenant.clazz
    optional    string    body    类名称
  --params.[N].tenant.id
    optional    integer    body    ID
  --params.[N].workingCopy
    optional    boolean    body    是否工作副本，默认值为：false
```

## 请求示例

1. 执行 `hcloud IDT SaveAllLifecycleTemplate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT SaveAllLifecycleTemplate --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "applicationId": "value",
    "params": [
      {
        "branch": {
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
          "id": 1,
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
          "needSetNullAttrs": [
            {}
          ],
          "rdmExtensionType": "value",
          "tenant": {
            "clazz": "value",
            "id": 1
          }
        },
        "checkOutTime": {
          "date": 1,
          "hours": 1,
          "minutes": 1,
          "month": 1,
          "nanos": 1,
          "seconds": 1,
          "time": 1,
          "year": 1
        },
        "checkOutUserName": "value",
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
        "extAttrMap": "value",
        "extAttrs": [
          {
            "name": "value",
            "value": "value"
          }
        ],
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
        "master": {
          "businessCode": "value",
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
          "nameEn": "value",
          "needSetNullAttrs": [
            {}
          ],
          "rdmExtensionType": "value",
          "tenant": {
            "clazz": "value",
            "id": 1
          }
        },
        "modifier": "value",
        "name": "value",
        "nameEn": "value",
        "needSetNullAttrs": [
          {}
        ],
        "rdmExtensionType": "value",
        "reserved": [
          {}
        ],
        "securityLevel": "value",
        "tenant": {
          "clazz": "value",
          "id": 1
        },
        "workingCopy": true
      }
    ]
  },
  "path": {
    "appName": "value"
  }
}
```

```bash
hcloud IDT SaveAllLifecycleTemplate --cli-profile=profileName --cli-jsonInput=request.json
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
