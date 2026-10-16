# ListLifecycleStateRefered

根据对象入参分页查询生命周期状态引用

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/basic/api/LifecycleState/queryLifecycleStateRefered/{{pageSize}}/{{curPage}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --tenantId
    optional    string    header    Tenant Id
  --appName
    required    string    path    appName
  --curPage
    required    integer    path    当前页
  --pageSize
    required    integer    path    每页大小
  --endIndex
    optional    integer    query    结束索引
  --maxPageSize
    optional    integer    query    最大分页数
  --startIndex
    optional    integer    query    起始索引
  --totalPages
    optional    integer    query    总页数
  --totalRows
    optional    integer    query    总行数
  --applicationId
    optional    string    body    应用ID
  --params.condition
    optional    string    body    排序字段
  --params.id
    optional    integer    body    状态id
  --params.sortCondition
    optional    string    body    排序类型
```

## 请求示例

1. 执行 `hcloud IDT ListLifecycleStateRefered --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT ListLifecycleStateRefered --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "applicationId": "value",
    "params": {
      "condition": "value",
      "id": 1,
      "sortCondition": "value"
    }
  },
  "path": {
    "appName": "value",
    "curPage": 1,
    "pageSize": 1
  },
  "query": {
    "endIndex": 1,
    "maxPageSize": 1,
    "startIndex": 1,
    "totalPages": 1,
    "totalRows": 1
  }
}
```

```bash
hcloud IDT ListLifecycleStateRefered --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].businessCode
    string    业务编码
  [N].description
    string    描述
  [N].descriptionEn
    string    英文描述
  [N].id
    integer    ID
  [N].name
    string    名称
  [N].nameEn
    string    英文名称
  [N].version
    string    版本号
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "businessCode": "string",
    "description": "string",
    "descriptionEn": "string",
    "id": 0,
    "name": "string",
    "nameEn": "string",
    "version": "string"
  }
]
```
### 成功响应示例（HTTP 201）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
