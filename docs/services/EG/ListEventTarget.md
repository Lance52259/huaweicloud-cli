# ListEventTarget

查询预置的事件目标分类，获取每个事件目标分类的字段定义。

- 云服务：EG（EG）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/target-catalogs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --fuzzy_label
    optional    string    query    指定查询的事件目标标签，模糊匹配
  --limit
    optional    integer    query    每页显示的条目数量，不能小于1或大于1000
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询，偏移量不能小于0
  --sort
    optional    string    query    指定查询排序
  --support_types
    optional    array<string>    query    事件目标支持方式：事件订阅：SUBSCRIPTION、事件流：FLOW
```

## 请求示例

1. 执行 `hcloud EG ListEventTarget --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EG ListEventTarget --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "fuzzy_label": "value",
    "limit": 1,
    "offset": 1,
    "sort": "value",
    "support_types": [
      "value1"
    ]
  }
}
```

```bash
hcloud EG ListEventTarget --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数
  size
    integer    本页数量
  items.[N].id
    string    事件目标分类ID
  items.[N].name
    string    事件目标分类名称
  items.[N].label
    string    事件目标分类名称展示说明
  items.[N].description
    string    事件目标分类描述
  items.[N].provider_type
    string    提供方类型，OFFICIAL：官方云服务事件目标；CUSTOM：第三方事件目标
  items.[N].parameters.[N].name
    string    目标参数名称
  items.[N].parameters.[N].label
    string    目标参数名称展示说明
  items.[N].parameters.[N].metadata
    object    参数展示元数据，比如是否必选，输入框类型等等
  items.[N].created_time
    string    创建UTC时间
  items.[N].updated_time
    string    更新UTC时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "created_time": "2021-12-09 09:00:00",
      "description": "函数云服务",
      "id": "3a0ee4f3-78a4-4123-80a3-7455e37f64e3",
      "label": "函数云服务",
      "name": "hc.functionGraph",
      "parameters": [
        {
          "label": "函数URN",
          "metadata": {},
          "name": "urn"
        }
      ],
      "provider_type": "OFFICIAL",
      "updated_time": "2021-12-09 09:00:00"
    }
  ],
  "size": 1,
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
