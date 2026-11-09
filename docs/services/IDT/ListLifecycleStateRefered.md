# ListLifecycleStateRefered

根据对象入参分页查询生命周期状态引用

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/basic/api/LifecycleState/queryLifecycleStateRefered/{{pageSize}}/{{curPage}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud IDT ListLifecycleStateRefered --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT ListLifecycleStateRefered --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "applicationId": "string",
    "params": {
      "condition": "string",
      "id": 0,
      "sortCondition": "string"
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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IDT ListLifecycleStateRefered --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
