# ExportInstanceDataByIdsfile

根据对象入参导出实例数据

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/basic/api/file/exportInstanceDataByIds`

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
    optional    string    body    租户ID
  --instanceIds.[N]
    optional    array<string>    body    实例数据ID
  --isTotal
    optional    boolean    body    统计全部
  --modelName
    optional    string    body    模型名称
  --modelNo
    optional    string    body    模型编码
  --pageVO.curPage
    optional    integer    body    当前页
  --pageVO.pageSize
    optional    integer    body    每页大小
  --pageVO.totalPages
    optional    integer    body    总页数
  --pageVO.totalRows
    optional    integer    body    总行数
  --queryVO.conditions.[N].conditionName
    optional    string    body    条件名-实体对象属性名
  --queryVO.conditions.[N].conditionValue
    optional    string    body    查询条件值(已过时)
  --queryVO.conditions.[N].conditionValues.[N]
    optional    array<string>    body    查询条件值，只有operator 为 in的情况是多值，其他情况都是单值
  --queryVO.conditions.[N].conditions.[N]
    optional    array<string>    body    查询条件列表。
  --queryVO.conditions.[N].ignoreStr
    optional    boolean    body    是否忽略大小写，默认为否
  --queryVO.conditions.[N].joinTableAlias
    optional    string    body    关联查询时被关联表的别名
  --queryVO.conditions.[N].joiner
    optional    string    body    是否忽略大小写，默认为否
  --queryVO.conditions.[N].operator
    optional    string    body    操作符（=，like,in,<,>,>=,<=,<>）
  --queryVO.conditions.[N].preCondition
    optional    string    body    当前condition对象的上一层级
  --queryVO.decrypt
    optional    boolean    body    是否加密
  --queryVO.entityType
    optional    string    body    实体类型
  --queryVO.filter.conditionName
    optional    string    body    条件名-实体对象属性名
  --queryVO.filter.conditionValue
    optional    string    body    查询条件值(已过时)
  --queryVO.filter.conditionValues.[N]
    optional    array<string>    body    查询条件值，只有operator 为 in的情况是多值，其他情况都是单值
  --queryVO.filter.conditions.[N]
    optional    array<string>    body    查询条件列表。
  --queryVO.filter.ignoreStr
    optional    boolean    body    是否忽略大小写，默认为否
  --queryVO.filter.joinTableAlias
    optional    string    body    关联查询时被关联表的别名
  --queryVO.filter.joiner
    optional    string    body    是否忽略大小写，默认为否
  --queryVO.filter.operator
    optional    string    body    操作符（=，like,in,<,>,>=,<=,<>）
  --queryVO.filter.preCondition
    optional    string    body    当前condition对象的上一层级
  --queryVO.isNeedTotal
    optional    boolean    body    是否需要查询总记录数
  --queryVO.isPresentAll
    optional    boolean    body    是否需要展示所有参考对象信息
  --queryVO.needPresentDetail.[N]
    optional    array<string>    body    需要展示详细信息的参考对象
  --queryVO.orderBy
    optional    string    body    排序字段
  --queryVO.orderByTableAlias
    optional    string    body    排序字段的表别名
  --queryVO.publicData
    optional    string    body    多租查询参数
  --queryVO.sort
    optional    string    body    排序方向
  --queryVO.sorts.[N].orderBy
    optional    string    body    排序字段
  --queryVO.sorts.[N].sort
    optional    string    body    排序方式（asc/desc）
  --queryVO.sorts.[N].sortInfo
    optional    string    body    排序信息。
  --queryVO.sorts.[N].sortInfoOrderBy
    optional    string    body    排序信息字段。
  --timeZone
    optional    string    body    timeZone
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IDT ExportInstanceDataByIdsfile --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT ExportInstanceDataByIdsfile --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "applicationId": "string",
    "instanceIds": [
      {}
    ],
    "isTotal": true,
    "modelName": "string",
    "modelNo": "string",
    "pageVO": {
      "curPage": 0,
      "pageSize": 0,
      "totalPages": 0,
      "totalRows": 0
    },
    "queryVO": {
      "conditions": [
        {
          "conditionName": "string",
          "conditionValue": "string",
          "conditionValues": [
            {}
          ],
          "conditions": [
            {}
          ],
          "ignoreStr": true,
          "joinTableAlias": "string",
          "joiner": "string",
          "operator": "string",
          "preCondition": "string"
        }
      ],
      "decrypt": true,
      "entityType": "string",
      "filter": {
        "conditionName": "string",
        "conditionValue": "string",
        "conditionValues": [
          {}
        ],
        "conditions": [
          {}
        ],
        "ignoreStr": true,
        "joinTableAlias": "string",
        "joiner": "string",
        "operator": "string",
        "preCondition": "string"
      },
      "isNeedTotal": true,
      "isPresentAll": true,
      "needPresentDetail": [
        {}
      ],
      "orderBy": "string",
      "orderByTableAlias": "string",
      "publicData": "EXCLUDE_PUBLIC_DATA",
      "sort": "string",
      "sorts": [
        {
          "orderBy": "string",
          "sort": "string",
          "sortInfo": "string",
          "sortInfoOrderBy": "string"
        }
      ]
    },
    "timeZone": "string"
  },
  "path": {
    "appName": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IDT ExportInstanceDataByIdsfile --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```
### 成功响应示例（HTTP 201）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
