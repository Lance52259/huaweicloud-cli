# PatchQueryRelatedObjectsXdmTeamAndTeamRoleRelationMember

batchQueryRelatedObjects

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/common/api/XDMTeamAndTeamRoleRelationMember/batchQueryRelatedObjects`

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
    optional    integer    query    当前页
  --endIndex
    optional    integer    query    结束索引
  --maxPageSize
    optional    integer    query    最大分页数
  --pageSize
    optional    integer    query    每页大小
  --startIndex
    optional    integer    query    起始索引
  --totalPages
    optional    integer    query    总页数
  --totalRows
    optional    integer    query    总行数
  --applicationId
    optional    string    body    应用ID
  --params.latestOnly
    optional    boolean    body    目标对象是否仅返回源对象关联的最新版本目标对象（仅对M-V有效，默认为false，即返回所有版本）
  --params.objectIds.[N]
    optional    array<integer>    body    对象ID列表
  --params.role
    optional    string    body    角色
```

## 请求示例

1. 执行 `hcloud IDT PatchQueryRelatedObjectsXdmTeamAndTeamRoleRelationMember --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT PatchQueryRelatedObjectsXdmTeamAndTeamRoleRelationMember --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "applicationId": "value",
    "params": {
      "latestOnly": true,
      "objectIds": [
        {}
      ],
      "role": "value"
    }
  },
  "path": {
    "appName": "value"
  },
  "query": {
    "curPage": 1,
    "endIndex": 1,
    "maxPageSize": 1,
    "pageSize": 1,
    "startIndex": 1,
    "totalPages": 1,
    "totalRows": 1
  }
}
```

```bash
hcloud IDT PatchQueryRelatedObjectsXdmTeamAndTeamRoleRelationMember --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N]
    array<object>    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {}
]
```
### 成功响应示例（HTTP 201）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
