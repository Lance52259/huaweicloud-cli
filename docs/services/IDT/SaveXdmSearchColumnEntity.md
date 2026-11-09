# SaveXdmSearchColumnEntity

save

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/common/api/XDMSearchColumnEntity/save`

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
  --params.[N].attrDesc
    optional    string    body    字段属性描述
  --params.[N].attrName
    optional    string    body    模型属性名称
  --params.[N].attrType.cnName
    optional    string    body    -
  --params.[N].attrType.code
    optional    string    body    -
  --params.[N].attrType.enName
    optional    string    body    -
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
  --params.[N].datamodelVersionId
    optional    string    body    数据模型版本id
  --params.[N].description
    optional    string    body    描述
  --params.[N].displayUsage
    optional    boolean    body    是否用于展示
  --params.[N].dmVersionName
    optional    string    body    数据模型/关系实体名称
  --params.[N].holderType.cnName
    optional    string    body    -
  --params.[N].holderType.code
    optional    string    body    -
  --params.[N].holderType.enName
    optional    string    body    -
  --params.[N].id
    optional    integer    body    ID
  --params.[N].indexName
    optional    string    body    索引字段名称
  --params.[N].indexType.cnName
    optional    string    body    -
  --params.[N].indexType.code
    optional    string    body    -
  --params.[N].indexType.enName
    optional    string    body    -
  --params.[N].isExtendAttr
    optional    boolean    body    是否扩展属性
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
  --params.[N].matchType.cnName
    optional    string    body    -
  --params.[N].matchType.code
    optional    string    body    -
  --params.[N].matchType.enName
    optional    string    body    -
  --params.[N].modifier
    optional    string    body    修改人，格式为“工号+姓名”。例如：00000+张三
  --params.[N].name
    optional    string    body    名称
  --params.[N].needSetNullAttrs.[N]
    optional    array<string>    body    设置NULL值
  --params.[N].rdmExtensionType
    optional    string    body    扩展类型
  --params.[N].searchServDefineVersion.clazz
    optional    string    body    类名称
  --params.[N].searchServDefineVersion.id
    optional    integer    body    ID
  --params.[N].searchUsage
    optional    boolean    body    是否用于搜索
  --params.[N].securityLevel
    optional    string    body    安全级别
  --params.[N].segMothod.[N].cnName
    optional    string    body    -
  --params.[N].segMothod.[N].code
    optional    string    body    -
  --params.[N].segMothod.[N].enName
    optional    string    body    -
  --params.[N].segOption.cnName
    optional    string    body    -
  --params.[N].segOption.code
    optional    string    body    -
  --params.[N].segOption.enName
    optional    string    body    -
  --params.[N].tenant.clazz
    optional    string    body    类名称
  --params.[N].tenant.id
    optional    integer    body    ID
  --params.[N].treeId
    optional    string    body    祖先节点到当前节点的链路标识
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IDT SaveXdmSearchColumnEntity --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT SaveXdmSearchColumnEntity --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "applicationId": "string",
    "params": [
      {
        "attrDesc": "string",
        "attrName": "string",
        "attrType": {
          "cnName": "string",
          "code": "string",
          "enName": "string"
        },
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
        "datamodelVersionId": "string",
        "description": "string",
        "displayUsage": false,
        "dmVersionName": "string",
        "holderType": {
          "cnName": "string",
          "code": "string",
          "enName": "string"
        },
        "id": 0,
        "indexName": "string",
        "indexType": {
          "cnName": "string",
          "code": "string",
          "enName": "string"
        },
        "isExtendAttr": false,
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
        "matchType": {
          "cnName": "string",
          "code": "string",
          "enName": "string"
        },
        "modifier": "string",
        "name": "string",
        "needSetNullAttrs": [
          {}
        ],
        "rdmExtensionType": "string",
        "searchServDefineVersion": {
          "clazz": "string",
          "id": 0
        },
        "searchUsage": false,
        "securityLevel": "string",
        "segMothod": [
          {
            "cnName": "string",
            "code": "string",
            "enName": "string"
          }
        ],
        "segOption": {
          "cnName": "string",
          "code": "string",
          "enName": "string"
        },
        "tenant": {
          "clazz": "string",
          "id": 0
        },
        "treeId": "string"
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
hcloud IDT SaveXdmSearchColumnEntity --cli-profile=profileName --cli-jsonInput=request.json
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
