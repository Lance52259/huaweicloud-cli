# ListAimMsgSignature

该接口用于用户查询已创建的短信签名。

- 云服务：KooMessage（KooMessage）
- 接口版本：v1
- 请求方式：`GET /v1/sms/signatures`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --app_name
    optional    string    query    应用名称。
  --begin_time
    optional    string    query    开始时间。
  --end_time
    optional    string    query    结束时间。
  --limit
    optional    integer    query    每页显示的条目数量。
  --offset
    optional    string    query    偏移量，表示从此偏移量开始查询，offset大于等于0。
  --signature_id
    optional    string    query    签名ID。
  --signature_name
    optional    string    query    签名名称。
  --signature_type
    optional    string    query    签名类型。
  --status
    optional    string    query    状态。
```

## 请求示例

1. 执行 `hcloud KooMessage ListAimMsgSignature --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooMessage ListAimMsgSignature --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "app_name": "value",
    "begin_time": "value",
    "end_time": "value",
    "limit": 1,
    "offset": "value",
    "signature_id": "value",
    "signature_name": "value",
    "signature_type": "value",
    "status": "value"
  }
}
```

```bash
hcloud KooMessage ListAimMsgSignature --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.[N].signature_name
    string    签名名称。
  result.[N].signature_id
    string    签名ID。
  result.[N].signature_type
    string    签名类型。
  result.[N].app_name
    string    应用名称。
  result.[N].app_id
    string    应用ID。
  result.[N].apply_desc
    string    申请说明。
  result.[N].channel_num
    string    国内短信通道号，仅当签名审核成功，运营人员配置完成后返回。
  result.[N].file_id
    string    营业执照文件ID。
  result.[N].status
    string    状态。
  result.[N].signature_source
    integer    签名来源。
  result.[N].is_involved_third
    string    是否涉及第三方权益。
  result.[N].power_attorney_file_id
    string    授权委托书文件ID。
  result.[N].urge_status
    string    催审状态。
  result.[N].urge_time
    string    催审时间。
  result.[N].urge_desc
    string    催审描述。
  result.[N].review_desc
    string    审核意见。
  result.[N].source_title_content
    string    标题内容。
  result.[N].create_time
    string    创建时间。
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
    "limit": 10,
    "offset": 0,
    "total": 1
  },
  "result": [
    {
      "app_id": "2353cb25-c169-4e20-adcf-3****b4e0f9e",
      "app_name": "Huawei_12688",
      "apply_desc": "203测试",
      "channel_num": "882308042****",
      "create_time": "2023-08-07T02:28:45",
      "file_id": "c2d3613c-2864-48ce-8de6-db****23ad32",
      "is_involved_third": "no",
      "power_attorney_file_id": null,
      "review_desc": null,
      "signature_id": "23a73eef-0790-49e4-9735-7****27a3bc5",
      "signature_name": "签名创建测试5555",
      "signature_source": 0,
      "signature_type": "PROMOTION_TYPE",
      "source_title_content": "",
      "status": "PENDING_REVIEW",
      "urge_desc": null,
      "urge_status": null,
      "urge_time": null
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
