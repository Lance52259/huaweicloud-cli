# ListProducts

查询批量节点注册作业列表

- 云服务：IEF（IEF）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/productmgr/products`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ief-instance-id
    optional    string    header    铂金版实例ID，专业版实例为空值
  --limit
    optional    integer    query    查询返回记录的数量限制
  --offset
    optional    integer    query    偏移量，表示查询该偏移量后面的记录
  --sort
    optional    string    query    显示的条目排列顺序，使用:分隔参考值和顺序， 如sort=created_at%3Adesc表示根据创建时间逆序排列
```

## 请求示例

1. 执行 `hcloud IEF ListProducts --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEF ListProducts --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "sort": "value"
  }
}
```

```bash
hcloud IEF ListProducts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    产品作业数目
  products.[N].id
    string    产品id
  products.[N].name
    string    产品名称
  products.[N].description
    string    产品描述
  products.[N].attributes.{*}.value
    string    产品属性值
  products.[N].attributes.{*}.metadata.type
    string    产品属性值类型
  products.[N].project_id
    string    产品所属账号的项目ID
  products.[N].created_at
    integer    产品创建时间
  products.[N].tags.[N].key
    string    节点属性的key值，长度取值范围为1~128， 仅允许大小写英文字母、数字、下划线、中划线
  products.[N].tags.[N].value
    string    节点属性的value值，长度取值范围为1~256， 仅允许大小写英文字母、数字、下划线、中划线
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "products": [
    {
      "attributes": {},
      "created_at": 1667214079,
      "description": "",
      "id": "52b7e862-7b86-4b4d-b805-f580c4a25b0b",
      "name": "a",
      "project_id": "ed202955e111444e8ced21a1bd75fc59"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
