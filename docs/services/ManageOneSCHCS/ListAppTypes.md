# ListAppTypes

查询应用类型列表。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/application/v3.0/types`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    optional    integer    query    限制每页显示的条目数量,范围1-50。
  --name
    optional    string    query    应用类型名称。
  --start
    optional    integer    query    分页查询的起始位置。
  --type_id
    optional    string    query    类型 id。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListAppTypes --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListAppTypes --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "limit": 1,
    "name": "value",
    "start": 1,
    "type_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListAppTypes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "actual_total": 2,
  "total": 2,
  "types": [
    {
      "create_at": "xxxxxx",
      "description": "hello world",
      "domain_id": "test",
      "id": "12345asdfg",
      "name": "big data1"
    },
    {
      "create_at": "xxxxxx",
      "description": "hello world",
      "domain_id": "test",
      "id": "12345tgtgtgtgt",
      "name": "big data2"
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
