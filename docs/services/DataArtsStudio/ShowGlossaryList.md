# ShowGlossaryList

查询标签列表

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/tags`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    DataArts Studio工作空间ID
  --create_user
    optional    string    query    标签创建用户
  --end
    optional    string    query    结束时间
  --limit
    optional    string    query    分页参数:每页限定数量 缺省值：10
  --name
    optional    string    query    标签名
  --offset
    optional    string    query    分页参数：页数 缺省值：0
  --sort_by
    optional    string    query    排序字段 默认为createTime 缺省值：createTime
  --sort_order
    optional    string    query    排序方式 默认排序字段为降序 缺省值：desc
  --start
    optional    string    query    开始时间
  --type
    optional    string    query    标签类型 缺省值：all
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ShowGlossaryList --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ShowGlossaryList --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "create_user": "value",
    "end": "value",
    "limit": "value",
    "name": "value",
    "offset": "value",
    "sort_by": "value",
    "sort_order": "value",
    "start": "value",
    "type": "value"
  }
}
```

```bash
hcloud DataArtsStudio ShowGlossaryList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总数
  limit
    integer    分页参数limit
  offset
    integer    分页参数offset
  quota
    integer    指标配额
  tags.[N].name
    string    标签名称
  tags.[N].description
    string    描述
  tags.[N].guid
    string    标签的guid
  tags.[N].create_user
    string    创建用户
  tags.[N].create_time
    number    创建时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 20,
  "limit": 1,
  "offset": 1,
  "quota": 100,
  "tags": [
    {
      "create_time": 1663826213551,
      "create_user": "user_demo",
      "description": null,
      "guid": "b4412463-7253-4b60-8184-c938fe46d0aa",
      "name": "123"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
