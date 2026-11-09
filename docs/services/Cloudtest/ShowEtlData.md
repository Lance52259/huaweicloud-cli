# ShowEtlData

查询指定表的内容

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`POST /v4/testhub/etl/query-data`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --limit
    required    integer    body    分页大小，最大值1000
  --offset
    required    integer    body    分页偏移量
  --schema_no
    required    string    body    分库编号（数字类型）
  --table_name
    required    string    body    需要同步的表名称
  --end_time
    optional    string    body    查询时间段截止时间
  --filter_time_field
    optional    string    body    用于时间段过滤的字段
  --is_bak
    optional    string    body    是否是bak表数据
  --sort_field
    optional    string    body    用于时间排序的字段，不传默认按照更新时间排序
  --start_time
    optional    string    body    查询时间段起始时间
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest ShowEtlData --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest ShowEtlData --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "end_time": "2019-05-09T10:35:00+08:00",
    "filter_time_field": "tmssUpdateTime",
    "is_bak": "false",
    "limit": 100,
    "offset": 0,
    "schema_no": "1",
    "sort_field": "LASTMODIFIED",
    "start_time": "2019-05-09T10:35:00+08:00",
    "table_name": "TestItemData"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest ShowEtlData --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    success|error
  result.value
    string    -
  error.code
    string    业务失败的错误码
  error.reason
    string    业务失败的提示内容
  request_id
    string    由接口调用方传入，建议使用UUID保证请求的唯一性。
  server_address
    string    对内接口才有此属性
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error": {
    "code": "string",
    "reason": "string"
  },
  "request_id": "string",
  "result": {
    "value": "string"
  },
  "server_address": "string",
  "status": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
