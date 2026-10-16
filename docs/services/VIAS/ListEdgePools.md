# ListEdgePools

查询边缘资源池列表

- 云服务：VIAS（VIAS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/edge-pools`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --is_paged
    optional    boolean    query    是否分页
  --name_like
    optional    string    query    模糊查询名称，满足正则表达式^[a-z0-9-]{1,30}$
  --order_by
    optional    string    query    排序方式，根据传入的sort_name的值进行正序或倒序地排序。asc为正序，desc为倒序。
    枚举值：
    - asc
    - desc
  --page_num
    optional    integer    query    页大小
  --page_size
    optional    integer    query    第几页
  --sort_name
    optional    string    query    排序字段。枚举值：
    - created_at
    - updated_at
  --state
    optional    string    query    状态筛选，单选。枚举值：
    - Running
    - Abnormal
```

## 请求示例

1. 执行 `hcloud VIAS ListEdgePools --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VIAS ListEdgePools --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "is_paged": true,
    "name_like": "value",
    "order_by": "value",
    "page_num": 1,
    "page_size": 1,
    "sort_name": "value",
    "state": "value"
  }
}
```

```bash
hcloud VIAS ListEdgePools --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    边缘资源池总量
  edge_pools.[N].id
    string    边缘池ID
  edge_pools.[N].name
    string    边缘池名称
  edge_pools.[N].state
    string    边缘池状态
  edge_pools.[N].project_id
    string    用户项目ID
  edge_pools.[N].workspace_id
    string    工作空间ID
  edge_pools.[N].created_at
    integer    创建时间
  edge_pools.[N].updated_at
    integer    更新时间
  edge_pools.[N].description
    string    描述信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 2,
  "edge_pools": [
    {
      "created_at": 1685611513591,
      "id": "xxx",
      "name": "test1",
      "project_id": "xxx",
      "state": "Running",
      "updated_at": 1685611513591,
      "workspace_id": "0"
    },
    {
      "created_at": 1683344661036,
      "id": "xxx",
      "name": "test2",
      "project_id": "xxx",
      "state": "Running",
      "updated_at": 1683344661036,
      "workspace_id": "0"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "advice": "Ensure that the entered parameter is valid.",
  "detail": "string",
  "error_code": "VIAS.00010001",
  "error_msg": "Invalid parameter: user_id.",
  "params": [
    "string"
  ],
  "reason": "Invalid parameter."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "advice": "Ensure that the entered parameter is valid.",
  "detail": "string",
  "error_code": "VIAS.00010001",
  "error_msg": "Invalid parameter: user_id.",
  "params": [
    "string"
  ],
  "reason": "Invalid parameter."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
