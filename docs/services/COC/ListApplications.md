# ListApplications

查询应用。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`GET /v1/applications`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    required    integer    query    分页查询每页显示的条目数量
  --code
    optional    string    query    应用code
  --id_list
    optional    array<string>    query    id列表
  --marker
    optional    string    query    分页参数，上一页请求最后一个id
  --name_like
    optional    string    query    应用名称模糊匹配
  --parent_id
    optional    string    query    parent id
```

## 请求示例

1. 执行 `hcloud COC ListApplications --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC ListApplications --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "code": "value",
    "id_list": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "name_like": "value",
    "parent_id": "value"
  }
}
```

```bash
hcloud COC ListApplications --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.[N].id
    string    应用id
  data.[N].name
    string    应用名称
  data.[N].code
    string    应用code
  data.[N].domain_id
    string    租户id
  data.[N].parent_id
    string    父节点id
  data.[N].description
    string    描述信息
  data.[N].path
    string    应用path路径，由应用id用.拼接
  data.[N].is_collection
    boolean    是否为收藏应用
  data.[N].create_time
    string    创建时间
  data.[N].update_time
    string    修改时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "code": "string",
      "description": "description",
      "domain_id": "string",
      "id": "string",
      "name": "COC",
      "parent_id": "string",
      "path": "string"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
