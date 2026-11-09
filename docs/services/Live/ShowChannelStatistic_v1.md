# ShowChannelStatistic

查询频道的统计信息（入流scte35信号）

- 云服务：Live（Live）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/ott/channels/statistic`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Access-Control-Allow-External
    optional    string    header    服务鉴权Token，服务开启鉴权，必须携带Access-Control-Allow-External访问服务。
  --Access-Control-Allow-Internal
    optional    string    header    服务鉴权Token，服务开启鉴权，必须携带Access-Control-Allow-Internal访问服务。
  --limit
    optional    integer    query    每页记录数，取值范围[1,100]，默认值10。
  --offset
    optional    integer    query    偏移量。表示从此偏移量开始查询，offset大于等于0。
  --app_name
    required    string    body    组名或应用名。
  --domain
    required    string    body    频道推流域名。
  --id
    required    string    body    频道ID。频道唯一标识，为必填项。
  --type
    required    string    body    统计信息的类型，scte35。
  --region_type
    optional    string    body    **参数解释**：
    频道对应的region类型，是主region，还是备region
    **约束限制**：
    如果region_type不填，或是没有该字段，则按照主region处理
    **取值范围**：
    - master: 主region
    - slave: 备region
    - all: 所有region
  --scte35.end_time
    optional    integer    body    查询信号的结束时间，unix time，单位：秒；实际使用使用比start_time大。
  --scte35.start_time
    optional    integer    body    查询信号的起始时间，unix time，单位：秒。
  --scte35.type
    optional    string    body    信号类型：all/splice_insert/time_signal。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Live ShowChannelStatistic/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Live ShowChannelStatistic/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "app_name": "live",
    "domain": "www.huaweiott.pushdomain.com",
    "id": "channelId",
    "region_type": "master",
    "scte35": {
      "end_time": 1741658609,
      "start_time": 1741650609,
      "type": "all"
    },
    "type": "scte35"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Live ShowChannelStatistic/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  domain
    string    频道推流域名。
  app_name
    string    组名或应用名。
  id
    string    频道ID。频道唯一标识，为必填项。
  type
    string    统计信息的类型，scte35。
  scte35.total
    integer    查询到scet35信息的总个数。
  scte35.scte35_info.[N].type
    string    信号类型，splice_insert/time_signal。
  scte35.scte35_info.[N].event_id
    integer    广告信号的Event ID，Time Signal打印数组第一个。
  scte35.scte35_info.[N].start_date
    integer    广告信号的执行时间，unix time，单位：秒。
  scte35.scte35_info.[N].duration
    integer    广告信号时长，-1表示没有携带,单位：秒。
  scte35.scte35_info.[N].segmentation_type
    string    // Splice Insert填空"-"；
    // Time Signal，支持0x30，0x31，0x32，0x33，0x34，0x35，0x36，0x37
    // 0x30: ProviderAdvertisementStart
    // 0x31: ProviderAdvertisementEnd
    // 0x32: DistributorAdvertisementStart
    // 0x33: DistributorAdvertisementEnd
    // 0x34: ProviderPlacementOpportunityStart
    // 0x35: ProviderPlacementOpportunityEnd
    // 0x36: DistributorPlacementOpportunityStart
    // 0x37: DistributorPlacementOpportunityEnd
  scte35.scte35_info.[N].base64_data
    string    广告信号原始数据的base64值。
  scte35.scte35_info.[N].raw_splice
    string    广告信号全量信息。
  scte35.scte35_info.[N].region_type
    string    **参数解释**：
    该广告信号对应的region类型，是主region，还是备region
    **取值范围**：
     - master: 主region
     - slave: 备region
  scte35.scte35_info.[N].region
    string    **参数解释**：
    该广告信号对应的region区域
    **取值范围**：
    华为云的region
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "app_name": "live",
  "domain": "www.huaweiott.pushdomain.com",
  "id": "channelId",
  "scte35": {
    "scte35_info": [
      {
        "base64_data": "/DAlAAAAAAAAAP/wFAUAAAABf+/+AGAhYP4AKTLgAAEAAAAAjhdvmA==",
        "duration": 120,
        "event_id": 100,
        "raw_splice": "{\"table_id\":252,\"section_syntax_indicator\":false,\"private_indicator\":false,\"section_length\":32,\"protocol_version\":0,\"encrypted_packet\":false,\"encryption_algorithm\":0,\"pts_adjustment\":0,\"cw_index\":0,\"tier\":0,\"splice_command_length\":15,\"splice_command_type\":\"Splice Insert\",\"splice_command\":{\"splice_event_id\":9,\"splice_event_cancel_indicator\":false,\"out_of_network_indicator\":false,\"program_splice_flag\":true,\"duration_flag\":false,\"splice_immediate_flag\":false,\"splice_time\":{\"time_specified_flag\":true,\"pts_time\":429850800},\"unique_program_id\":0,\"avail_num\":0,\"avails_expected\":0},\"descriptor_loop_length\":0,\"descriptors\":[],\"crc32\":2510451559}",
        "segmentation_type": "Provider advertisement Start",
        "start_date": 1741594376,
        "type": "Splice Insert"
      },
      {
        "base64_data": "/DAlAAAAAAAAAP/wFAUAAAABf+/+AGAhYP4AKTLgAAEAAAAAjhdvmA==",
        "duration": 120,
        "event_id": 101,
        "raw_splice": "{\"table_id\":252,\"section_syntax_indicator\":false,\"private_indicator\":false,\"section_length\":32,\"protocol_version\":0,\"encrypted_packet\":false,\"encryption_algorithm\":0,\"pts_adjustment\":0,\"cw_index\":0,\"tier\":0,\"splice_command_length\":15,\"splice_command_type\":\"Splice Insert\",\"splice_command\":{\"splice_event_id\":9,\"splice_event_cancel_indicator\":false,\"out_of_network_indicator\":false,\"program_splice_flag\":true,\"duration_flag\":false,\"splice_immediate_flag\":false,\"splice_time\":{\"time_specified_flag\":true,\"pts_time\":429850800},\"unique_program_id\":0,\"avail_num\":0,\"avails_expected\":0},\"descriptor_loop_length\":0,\"descriptors\":[],\"crc32\":2510451559}",
        "segmentation_type": "Provider advertisement Start",
        "start_date": 1741594378,
        "type": "Splice Insert"
      }
    ],
    "total": 50
  },
  "type": "scte35"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "LIVE.103011099",
  "error_msg": "query channel statistic failed"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
