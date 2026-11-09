# CreateTransfer

该接口用于创建OBS转储，DIS转储，DMS转储。

- 云服务：LTS（LTS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/transfers`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --log_group_id
    required    string    body    日志组ID
  --log_streams.[N].log_stream_id
    required    string    body    日志流ID
  --log_transfer_info.log_storage_format
    required    string    body    日志转储格式。只支持"RAW", "JSON"。RAW是指原始日志格式，JSON是指JSON日志格式。OBS转储和DIS转储支持JSON和RAW，DMS转储仅支持RAW
  --log_transfer_info.log_transfer_detail.obs_bucket_name
    required    string    body    **参数解释：** 
    OBS转储日志桶名称。当创建OBS转储时，必填此参数。
    **约束限制：** 
    不涉及
  --log_transfer_info.log_transfer_detail.obs_period
    required    integer    body    **参数解释：** 
    OBS转储时间。当创建OBS转储时，必填此参数。与obs_period_unit组合，即"obs_period"+"obs_period_unit"，必须是"2min", "5min", "30min", "1hour", "3hour", "6hour","12hour"。
    **约束限制：** 
    不涉及。	
    **取值范围：** 
    1,2,3,5,6,12,30
  --log_transfer_info.log_transfer_detail.obs_period_unit
    required    string    body    **参数解释：** 
    OBS转储单位。当创建OBS转储时，必填此参数。与obs_period组合，即"obs_period"+"obs_period_unit"，必须是"2min", "5min", "30min", "1hour", "3hour", "6hour","12hour"。
    **约束限制：** 
    不涉及。	
    **取值范围：** 
    min,hour
  --log_transfer_info.log_transfer_mode
    required    string    body    日志转储方式。cycle是指周期性转储，realTime是指实时转储。OBS转储只支持"cycle"，DIS转储和DMS转储只支持"realTime"。
  --log_transfer_info.log_transfer_status
    required    string    body    日志转储状态，只支持"ENABLE","DISABLE","EXCEPTION"。ENABLE是指日志转储开启状态，DISABLE是指日志转储关闭状态，EXCEPTION是指日志转储异常状态
  --log_transfer_info.log_transfer_type
    required    string    body    日志转储类型。OBS指OBS日志转储，DIS指DIS日志转储，DMS指DMS日志转储
  --log_streams.[N].log_stream_name
    optional    string    body    日志流名称
  --log_transfer_info.log_agency_transfer.agency_domain_id
    optional    string    body    委托方账号ID
  --log_transfer_info.log_agency_transfer.agency_domain_name
    optional    string    body    委托方账号名称
  --log_transfer_info.log_agency_transfer.agency_name
    optional    string    body    委托方配置的委托名称
  --log_transfer_info.log_agency_transfer.agency_project_id
    optional    string    body    委托方项目ID
  --log_transfer_info.log_agency_transfer.be_agency_domain_id
    optional    string    body    被委托方账号ID，实际配置转储的账号ID
  --log_transfer_info.log_agency_transfer.be_agency_project_id
    optional    string    body    被委托方项目ID，实际配置转储的账号的项目ID
  --log_transfer_info.log_transfer_detail.dis_id
    optional    string    body    **参数解释：** 
    DIS转储通道ID。当创建DIS转储时，必填此参数。
    **约束限制：** 
    不涉及
  --log_transfer_info.log_transfer_detail.dis_name
    optional    string    body    **参数解释：** 
    DIS转储通道名称。当创建DIS转储时，必填此参数。
    **约束限制：** 
    不涉及
  --log_transfer_info.log_transfer_detail.invalid_field_value
    optional    string    body    **参数解释：** 
    dms转储JSON格式选填，无效字段填充
    **约束限制：** 
    不涉及
  --log_transfer_info.log_transfer_detail.kafka_id
    optional    string    body    **参数解释：** 
    DMS转储kafka ID。当创建DMS转储时，必填此参数。创建DMS转储前，需要使用kafka ID以及kafka Topic进行实例注册。详情见接口注册DMSkafka实例
    **约束限制：** 
    不涉及
  --log_transfer_info.log_transfer_detail.kafka_topic
    optional    string    body    **参数解释：** 
    DMS转储kafka topic。当创建DMS转储时，必填此参数。创建DMS转储前，需要使用kafka ID以及kafka Topic进行实例注册。详情见接口注册DMSkafka实例
    **约束限制：** 
    不涉及
  --log_transfer_info.log_transfer_detail.lts_tags.[N]
    optional    array<string>    body    **参数解释：** 
    dms转储JSON格式选填，可以转储tag字段
    **约束限制：** 
    不涉及
  --log_transfer_info.log_transfer_detail.obs_dir_pre_fix_name
    optional    string    body    **参数解释：** 
    OBS转储自定义转储路径。当创建OBS转储时，根据需要选填此参数。
    **约束限制：** 
    不涉及
  --log_transfer_info.log_transfer_detail.obs_encrypted_enable
    optional    boolean    body    **参数解释：** 
    OBS是否开启加密。
    **约束限制：** 
    不涉及
  --log_transfer_info.log_transfer_detail.obs_encrypted_id
    optional    string    body    **参数解释：** 
    OBS转储KMS密钥ID。根据OBS转储日志桶是否加密判断，若OBS转储日志加密桶则必须填写该参数，若OBS转储日志桶则不需要此参数
    **约束限制：** 
    不涉及
  --log_transfer_info.log_transfer_detail.obs_eps_id
    optional    string    body    **参数解释：** 
    OBS企业项目ID。
    **约束限制：** 
    不涉及
  --log_transfer_info.log_transfer_detail.obs_prefix_name
    optional    string    body    **参数解释：** 
    OBS转储日志文件前缀。当创建OBS转储时，根据需要选填此参数。
    **约束限制：** 
    不涉及
  --log_transfer_info.log_transfer_detail.obs_time_zone
    optional    string    body    **参数解释：** 
    OBS转储时区。参数选择参考OBS转储时区表。如果选择该参数，则必须选择obs_time_zone_id。
    **约束限制：** 
    不涉及
  --log_transfer_info.log_transfer_detail.obs_time_zone_id
    optional    string    body    **参数解释：** 
    OBS转储时区ID。参数选择参考OBS转储时区表。如果选择该参数，则必须选择obs_time_zone。
    **约束限制：** 
    不涉及
  --log_transfer_info.log_transfer_detail.stream_tags.[N]
    optional    array<string>    body    **参数解释：** 
    dms转储JSON格式选填，可以转储日志流标签字段
    **约束限制：** 
    不涉及
  --log_transfer_info.log_transfer_detail.struct_fields.[N]
    optional    array<string>    body    **参数解释：** 
    dms转储JSON格式选填，可以转储结构化字段
    **约束限制：** 
    不涉及
  --log_transfer_info.log_transfer_detail.tags.[N]
    optional    array<string>    body    **参数解释：** 
    若开启tag投递，该字段必须包含主机信息：hostIP、hostId、hostName、pathFile、collectTime；
    公共字段有：logStreamName、regionName、logGroupName、projectId，为可选填；开启转储标签：streamTag，可选填
    **约束限制：** 
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud LTS CreateTransfer --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LTS CreateTransfer --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "log_group_id": "8ba9e43f-be60-4d8c-9015-xxxxxxxxxxxx",
    "log_streams": [
      {
        "log_stream_id": "c776e1a7-8548-430a-afe5-xxxxxxxxxxxx",
        "log_stream_name": "value"
      }
    ],
    "log_transfer_info": {
      "log_agency_transfer": {
        "agency_domain_id": "1d26cc8c86a840e28a4f8d0d078xxxxx",
        "agency_domain_name": "paas_apm_z004xxxxx_xx",
        "agency_name": "test20210325",
        "agency_project_id": "2a473356cca5487f8373be891bfxxxxx",
        "be_agency_domain_id": "1d26cc8c86a840e28a4f8d0d078xxxxx",
        "be_agency_project_id": "2a473356cca5487f8373be891bfxxxxx"
      },
      "log_storage_format": "XXX",
      "log_transfer_detail": {
        "dis_id": "value",
        "dis_name": "value",
        "invalid_field_value": "value",
        "kafka_id": "value",
        "kafka_topic": "value",
        "lts_tags": [
          {}
        ],
        "obs_bucket_name": "value",
        "obs_dir_pre_fix_name": "value",
        "obs_encrypted_enable": true,
        "obs_encrypted_id": "value",
        "obs_eps_id": "value",
        "obs_period": 1,
        "obs_period_unit": "value",
        "obs_prefix_name": "value",
        "obs_time_zone": "value",
        "obs_time_zone_id": "value",
        "stream_tags": [
          {}
        ],
        "struct_fields": [
          {}
        ],
        "tags": [
          {}
        ]
      },
      "log_transfer_mode": "cycle",
      "log_transfer_status": "ENABLE",
      "log_transfer_type": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud LTS CreateTransfer --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\"log_group_id\":\"9a7e2183-2d6d-4732-9a9b-e897fd4e49e0\",\"log_group_name\":\"lts-group-kafka\",\"log_streams\":[{\"log_stream_id\":\"839dac89-35af-4db2-ab4a-a7dda0d0d3f8\",\"log_stream_name\":\"lts-topic-kafka\"}],\"log_transfer_id\":\"ddced522-233a-4181-a5fc-7b458c819afc\",\"log_transfer_info\":{\"log_create_time\":1634802241847,\"log_storage_format\":\"JSON\",\"log_agency_transfer\":{\"agency_domain_id\":\"1d26cc8c86a840e28a4f8d0d078xxxxx\",\"agency_domain_name\":\"paas_apm_z004xxxxx_xx\",\"agency_name\":\"test20210325\",\"agency_project_id\":\"2a473356cca5487f8373be891bfxxxxx\",\"be_agency_domain_id\":\"1d26cc8c86a840e28a4f8d0d078xxxxx\",\"be_agency_project_id\":\"2a473356cca5487f8373be891bfxxxxx\"},\"log_transfer_detail\":{//当创建OBS转储时，会返回如下参数\"obs_period\":2,\"obs_prefix_name\":\"\",\"obs_period_unit\":\"min\",\"obs_transfer_path\":\"/0002/LogTanks/cn-north-7/\",\"obs_eps_id\":\"0\",\"obs_bucket_name\":\"0002\",\"obs_encrypted_enable\":false,\"obs_dir_pre_fix_name\":\"\"//当创建DIS转储时，会返回如下参数\"dis_id\":\"xxxxx\",\"dis_name\":\"xxxxxx\",//当创建DMS转储时，会返回如下参数\"kafka_id\":\"xxxxxx\",\"kafka_topic\":\"xxxxx\"},\"log_transfer_mode\":\"cycle\",\"log_transfer_status\":\"ENABLE\",\"log_transfer_type\":\"OBS\"}}"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "LTS.0207",
  "error_msg": "The log stream is associated by transfer"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "LTS.0010",
  "error_msg": "The system encountered an internal error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
