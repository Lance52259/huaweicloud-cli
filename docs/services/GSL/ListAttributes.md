# ListAttributes

查询自定义属性列表接口

- 云服务：GSL（GSL）
- 接口版本：v3
- 请求方式：`GET /v1/attributes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --cust_attr_name
    optional    string    query    自定义属性名称
  --limit
    optional    integer    query    分页查询时每页显示的记录数，默认值为10，取值范围为10-500的整数
  --offset
    optional    integer    query    分页查询时的页码数，默认值为1，取值范围为1-1000000的整数
  --status
    optional    integer    query    自定义属性状态：0 未启用，1 已启用。
```

## 请求示例

1. 执行 `hcloud GSL ListAttributes --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GSL ListAttributes --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "cust_attr_name": "value",
    "limit": 1,
    "offset": 1,
    "status": 1
  }
}
```

```bash
hcloud GSL ListAttributes --cli-profile=profileName --cli-jsonInput=request.json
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
  attributes.[N].id
    integer    自定义属性标识
  attributes.[N].default_attr_name_cn
    string    默认属性名称中文
  attributes.[N].default_attr_name_en
    string    默认属性名称英文
  attributes.[N].cust_attr_name
    string    自定义属性名称
  attributes.[N].status
    integer    自定义属性状态：0 未启用，1 已启用。
  attributes.[N].create_time
    string    创建时间
  attributes.[N].modify_time
    string    更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "attributes": [
    {
      "create_time": "232323",
      "cust_attr_name": "广东深圳",
      "default_attr_name_cn": "自定义属性一",
      "default_attr_name_en": "customer_attributes1",
      "id": 1,
      "modify_time": "232323",
      "status": 0
    }
  ],
  "count": 20,
  "limit": 10,
  "offset": 1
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
