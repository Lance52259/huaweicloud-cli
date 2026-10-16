# ListAimMsgApp

该接口用于用户查询已创建的短信应用。

- 云服务：KooMessage（KooMessage）
- 接口版本：v1
- 请求方式：`GET /v1/sms/apps`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --app_name
    optional    string    query    应用名称。
  --begin_time
    optional    string    query    创建时间筛选-开始时间。格式为：2019-10-12T07:20:50Z。
  --end_time
    optional    string    query    创建时间筛选-结束时间。格式为：2019-10-12T07:20:50Z。
  --limit
    optional    integer    query    每页显示的条目数量。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询，offset大于等于0。
  --status
    optional    string    query    应用状态。
```

## 请求示例

1. 执行 `hcloud KooMessage ListAimMsgApp --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooMessage ListAimMsgApp --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "app_name": "value",
    "begin_time": "value",
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "status": "value"
  }
}
```

```bash
hcloud KooMessage ListAimMsgApp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.[N].app_id
    string    应用ID，用于获取、修改应用的唯一标识。
  result.[N].app_name
    string    应用名称。
  result.[N].status
    string    状态。
  result.[N].region
    string    地域。
  result.[N].create_time
    string    创建时间，格式：yyyy-MM-dd'T'HH:mm:ss。
  result.[N].up_link_addr
    string    上行短信地址。
  page_info.offset
    integer    偏移量，表示从此偏移量开始查询，offset大于等于0。
  page_info.limit
    integer    每页显示的条目数量。
  page_info.total
    integer    总条数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "limit": 2,
    "offset": 0,
    "total": 1
  },
  "result": [
    {
      "app_id": "2353cb25-c169-4e20-adcf-****7b4e0f9e",
      "app_name": "AAAAA",
      "create_time": "2023-08-07T02:21:26",
      "region": "cn",
      "status": "LAUNCHED",
      "up_link_addr": "https://www.huaweicloud.com/sms/receive"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
