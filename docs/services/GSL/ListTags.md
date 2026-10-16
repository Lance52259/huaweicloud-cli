# ListTags

查询标签列表

- 云服务：GSL（GSL）
- 接口版本：v3
- 请求方式：`GET /v1/tags`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    optional    integer    query    分页查询时每页显示的记录数，默认值为10，取值范围为10-500的整数
  --offset
    optional    integer    query    分页查询时的页码数，默认值为1，取值范围为1-1000000的整数
  --status
    optional    integer    query    标签状态，0未使用，1使用中。
  --tag_name
    optional    string    query    标签名称
```

## 请求示例

1. 执行 `hcloud GSL ListTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GSL ListTags --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "limit": 1,
    "offset": 1,
    "status": 1,
    "tag_name": "value"
  }
}
```

```bash
hcloud GSL ListTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  limit
    integer    每页记录数
  offset
    integer    页码
  count
    integer    记录总数
  tags.[N].id
    integer    标签标识
  tags.[N].tag_name
    string    标签名称
  tags.[N].status
    integer    标签状态，0未使用，1使用中。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 20,
  "limit": 10,
  "offset": 1,
  "tags": [
    {
      "id": 1,
      "status": 0,
      "tag_name": "测试标签"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "GSL.00020004",
  "error_msg": "参数异常"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "GSL.00020003",
  "error_msg": "系统繁忙，请稍后重试。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
