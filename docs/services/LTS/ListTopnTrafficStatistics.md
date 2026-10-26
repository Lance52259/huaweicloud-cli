# ListTopnTrafficStatistics

统计top n的日志组或日志流流量

- 云服务：LTS（LTS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/lts/topn-traffic-statistics`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --end_time
    required    integer    body    结束时间时间戳，毫秒时间
  --filter.{*}
    required    string    body    过滤条件 {
        "log_group_id": "xxxxxx"
    }过滤器，为一个map结构，键为过滤属性，值为属性值，不支持模糊匹配
  --is_desc
    required    boolean    body    是否降序  true / false
  --resource_type
    required    string    body    资源类型，log_group / log_stream / tenant
  --search_list.[N]
    required    array<string>    body    查询数据类型，字符串数组可多种搭配，只能在index/write/storage/basicTransfer/seniorTransfer/coldStorage中选填
  --sort_by
    required    string    body    排序依据，index/write/storage/basicTransfer/seniorTransfer/coldStorage，必须是search_list中存在的数据
  --start_time
    required    integer    body    开始时间时间戳，毫秒时间，最多支持30天范围内的查询
  --topn
    required    integer    body    查询前多少数据，范围1~100
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud LTS ListTopnTrafficStatistics --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LTS ListTopnTrafficStatistics --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "end_time": 1,
    "filter": {
      "{*}": "value"
    },
    "is_desc": true,
    "resource_type": "value",
    "search_list": [
      {}
    ],
    "sort_by": "value",
    "start_time": 1,
    "topn": 1
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud LTS ListTopnTrafficStatistics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "results": [
    {
      "index_traffic": 0,
      "log_stream_id": "6fd93d47-7630-4284-a622-311d0082f6bb",
      "log_stream_name": "cmdb-cce-cluster",
      "storage": 59810657587,
      "write_traffic": 0
    },
    {
      "index_traffic": 0,
      "log_stream_id": "504ec3dd-ac28-4783-babb-22a49f36afe3",
      "log_stream_name": "CMSkaifatest",
      "storage": 20033606015,
      "write_traffic": 0
    },
    {
      "index_traffic": 6825703991,
      "log_stream_id": "a14dacb0-5a13-43a8-89a3-ea5424d95133",
      "log_stream_name": "ELB",
      "storage": 15659303771,
      "write_traffic": 1365140798.2
    },
    {
      "index_traffic": 302172889,
      "log_stream_id": "25fe7494-7395-438e-8340-647613673ffa",
      "log_stream_name": "LTStest-916-statefulset",
      "storage": 316552589,
      "write_traffic": 60434577.8
    },
    {
      "index_traffic": 0,
      "log_stream_id": "956586fc-b828-44be-8672-0a323962a8fa",
      "log_stream_name": "mongodb_slow",
      "storage": 0,
      "write_traffic": 0
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "errorCode": "LTS.0208",
  "errorMessage": "The log stream does not existed"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "errorCode": "LTS.0203",
  "errorMessage": "Internal Server Error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
