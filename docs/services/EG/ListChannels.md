# ListChannels

查询事件通道列表，包括系统通道和自定义通道。

- 云服务：EG（EG）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/channels`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    optional    string    query    指定查询的企业项目id，精确匹配
  --fuzzy_name
    optional    string    query    指定查询的事件通道名称，模糊匹配
  --limit
    optional    integer    query    每页显示的条目数量，不能小于1或大于1000
  --name
    optional    string    query    指定查询的事件通道名称，精准匹配
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询，偏移量不能小于0
  --provider_type
    optional    string    query    指定查询提供方的类型
  --sort
    optional    string    query    指定查询排序
```

## 请求示例

1. 执行 `hcloud EG ListChannels --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EG ListChannels --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "fuzzy_name": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "provider_type": "value",
    "sort": "value"
  }
}
```

```bash
hcloud EG ListChannels --cli-profile=profileName --cli-jsonInput=request.json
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
    string    通道ID
  items.[N].name
    string    通道名称
  items.[N].description
    string    通道描述
  items.[N].provider_type
    string    通道提供方类型，OFFICIAL：官方事件通道；CUSTOM：自定义事件通道；PARTNER：伙伴事件通道
  items.[N].created_time
    string    创建UTC时间
  items.[N].updated_time
    string    更新UTC时间
  items.[N].enterprise_project_id
    string    企业项目id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "created_time": "2021-12-09 09:00:00",
      "description": "first channel",
      "enterprise_project_id": "string",
      "id": "bd14144e-8f3c-43d6-bdfd-bf09b52c2b96",
      "name": "channel",
      "provider_type": "CUSTOM",
      "updated_time": "2021-12-09 09:00:00"
    }
  ],
  "size": 1,
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
