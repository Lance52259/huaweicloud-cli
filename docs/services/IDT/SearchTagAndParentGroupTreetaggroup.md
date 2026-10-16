# SearchTagAndParentGroupTreetaggroup

根据标签名称模糊查询标签分组树子节点

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`GET /rdm_{{appName}}_app/services/rdm/basic/api/taggroup/findTagAndParentGroupTree`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --tenantId
    optional    string    header    Tenant Id
  --appName
    required    string    path    appName
  --filterCustomTag
    required    boolean    query    是否过滤服务编排标签
  --nameType
    required    string    query    名称中英文类型 nameCn/nameEn
  --tagName
    required    string    query    标签名称
  --parentId
    optional    integer    query    父节点id
```

## 请求示例

1. 执行 `hcloud IDT SearchTagAndParentGroupTreetaggroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT SearchTagAndParentGroupTreetaggroup --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "appName": "value"
  },
  "query": {
    "filterCustomTag": true,
    "nameType": "value",
    "parentId": 1,
    "tagName": "value"
  }
}
```

```bash
hcloud IDT SearchTagAndParentGroupTreetaggroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  color.alias
    string    -
  color.cnName
    string    -
  color.code
    string    -
  color.enName
    string    -
  createTime.date
    integer    -
  createTime.day
    integer    -
  createTime.hours
    integer    -
  createTime.minutes
    integer    -
  createTime.month
    integer    -
  createTime.nanos
    integer    -
  createTime.seconds
    integer    -
  createTime.time
    integer    -
  createTime.timezoneOffset
    integer    -
  createTime.year
    integer    -
  creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三
  description
    string    描述
  id
    integer    ID
  lastUpdateTime.date
    integer    -
  lastUpdateTime.day
    integer    -
  lastUpdateTime.hours
    integer    -
  lastUpdateTime.minutes
    integer    -
  lastUpdateTime.month
    integer    -
  lastUpdateTime.nanos
    integer    -
  lastUpdateTime.seconds
    integer    -
  lastUpdateTime.time
    integer    -
  lastUpdateTime.timezoneOffset
    integer    -
  lastUpdateTime.year
    integer    -
  modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三
  nameCn
    string    名称
  nameEn
    string    英文名称
  parentId
    integer    父节点ID
  type
    string    便签组树节点类型
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "children": [
    null
  ],
  "color": {
    "alias": "string",
    "cnName": "string",
    "code": "string",
    "enName": "string"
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
  "creator": "string",
  "description": "string",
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
  "nameCn": "string",
  "nameEn": "string",
  "parentId": 0,
  "type": "GROUP"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
