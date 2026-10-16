# ListAimMsgTemplate

该接口用于用户查询已创建的短信模板。

- 云服务：KooMessage（KooMessage）
- 接口版本：v1
- 请求方式：`GET /v1/sms/templates`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --app_name
    optional    string    query    应用名称。
  --end_time
    optional    string    query    结束时间。
  --flow_status
    optional    string    query    流程状态。
  --limit
    optional    integer    query    每页显示的条目数量。
  --offset
    optional    integer    query    偏移量。表示从偏移量开始查询，offset大于等于0。
  --start_time
    optional    string    query    开始时间。
  --template_id
    optional    string    query    模板ID。
  --template_name
    optional    string    query    模板名称。
  --template_type
    optional    string    query    模板类型。
```

## 请求示例

1. 执行 `hcloud KooMessage ListAimMsgTemplate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooMessage ListAimMsgTemplate --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "app_name": "value",
    "end_time": "value",
    "flow_status": "value",
    "limit": 1,
    "offset": 1,
    "start_time": "value",
    "template_id": "value",
    "template_name": "value",
    "template_type": "value"
  }
}
```

```bash
hcloud KooMessage ListAimMsgTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.[N].template_id
    string    模板ID。
  result.[N].template_name
    string    模板名称。
  result.[N].create_time
    string    创建时间。
  result.[N].template_type
    string    模板类型。
  result.[N].app_id
    string    应用ID。
  result.[N].app_name
    string    应用名称。
  result.[N].signature_id
    string    签名ID。
  result.[N].template_content
    string    模板内容。
  result.[N].template_desc
    string    申请描述。
  result.[N].has_variable
    string    是否有变量。
  result.[N].flow_status
    string    流程状态。
  result.[N].status
    string    模板状态。
  result.[N].universal_template
    integer    是否是通用模板。
  result.[N].urge_status
    string    催审状态。
  result.[N].urge_time
    string    催审时间。
  result.[N].urge_desc
    string    催审描述。
  result.[N].review_desc
    string    审批描述。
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
    "offset": 1,
    "total": 148
  },
  "result": [
    {
      "app_id": "707b236a-b58b-41fc-b552-****eaaa19af",
      "app_name": "APP1",
      "create_time": "2023-08-04 07:53:40",
      "flow_status": "Adopted",
      "has_variable": "Yes",
      "review_desc": "请审批",
      "signature_id": "65ba0c56-aa84-4e68-86a7-****62c50707",
      "status": "Normal",
      "template_content": "华为云内部测试使用。${1} 回T取关",
      "template_desc": "",
      "template_id": "1512***6",
      "template_name": "营销类07模板",
      "template_type": "PROMOTION_TYPE",
      "universal_template": null,
      "urge_desc": null,
      "urge_status": "NO",
      "urge_time": null
    },
    {
      "app_id": "707b236a-b58b-41fc-b552-****eaaa19af",
      "app_name": "APP1",
      "create_time": "2023-08-04 07:45:08",
      "flow_status": "Adopted",
      "has_variable": "Yes",
      "review_desc": "请审批",
      "signature_id": "af98bc62-cc8b-407e-a37a-****726c19d6",
      "status": "Normal",
      "template_content": "测试一体化营销套餐006号${1} 回T取关",
      "template_desc": "",
      "template_id": "1512***5",
      "template_name": "营销类06模板",
      "template_type": "PROMOTION_TYPE",
      "universal_template": null,
      "urge_desc": null,
      "urge_status": "NO",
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
