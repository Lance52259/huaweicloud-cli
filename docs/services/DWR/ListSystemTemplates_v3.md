# ListSystemTemplates

本接口用于按名称查询系统内置算子列表。

- 云服务：DWR（DWR）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/actiontemplates`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --category
    optional    string    query    算子模板的分类。
  --limit
    optional    integer    query    请求返回的最大记录条数。limit取值最小1，最大1000，不设置则取默认值10。
  --offset
    optional    integer    query    查询的起始位置。start大于等于1，最大1000，不设置则取默认值1。
  --prefix
    optional    string    query    模板前缀。
```

## 请求示例

1. 执行 `hcloud DWR ListSystemTemplates/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWR ListSystemTemplates/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "category": "value",
    "limit": 1,
    "offset": 1,
    "prefix": "value"
  }
}
```

```bash
hcloud DWR ListSystemTemplates/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    列表条目数。
  action_templates.[N].name
    string    名称。
  action_templates.[N].category
    string    第三方算子模板的分类。默认分类为FileProcess,MediaProcess,ImageProcess,ContentReview,NotificationProcess,VoiceInteraction
  offset
    integer    下一次查询的起始位置。
    下一次查询的起始位置。
  is_truncated
    boolean    如果本次没有返回全部结果，响应请求中将包含此字段，用于标明本次请求列举到的最后一个算子。如果is_truncated为false，该字段不会返回。
  total
    integer    查询到符合条件的列表总条数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"HTTP/1.1 200 OK  \nDate: Thu, 27 Aug 2020 12:38:10 GMT  \nContent-Length: 100 \nContent-Type: application/json \nX-Request-ID: 6a63a18b8bab40ffb71ebd9cb80d0085 \n{ \n    \"count\": 1, \n    \"action_templates\": [{ \n        \"name\": \"MediaTranscode\", \n        \"category\": \"MediaProcess\" \n    }] \n}\n"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": 0,
  "error_msg": "string",
  "request_id": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": 0,
  "error_msg": "string",
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
