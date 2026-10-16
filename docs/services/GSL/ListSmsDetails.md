# ListSmsDetails

短信发送详情，接口仅支持开通短信套餐的中国移动与中国电信卡调用

- 云服务：GSL（GSL）
- 接口版本：v3
- 请求方式：`GET /v1/sms-send-infos/details`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --cid
    optional    string    query    容器ID
  --end_time
    optional    string    query    结束时间
  --limit
    optional    integer    query    分页查询时每页显示的记录数，默认值为10，取值范围为10-500的整数
  --offset
    optional    integer    query    分页查询时的页码数，默认值为1，取值范围为1-1000000的整数
  --start_time
    optional    string    query    开始时间
```

## 请求示例

1. 执行 `hcloud GSL ListSmsDetails --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GSL ListSmsDetails --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "cid": "value",
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "start_time": "value"
  }
}
```

```bash
hcloud GSL ListSmsDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  limit
    integer    每页的记录数
  offset
    integer    页码，最小值是1，最大值为1000000。默认值是1.
  count
    integer    记录总数
  sms_details.[N].cid
    string    容器ID
  sms_details.[N].msisdn
    string    MSISDN
  sms_details.[N].sent_time
    string    发送时间
  sms_details.[N].received_time
    string    接收时间
  sms_details.[N].sms_status
    integer    短信状态:1发送中 2.已送达 3.失败
  sms_details.[N].sms_content
    string    短信内容
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
10
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
