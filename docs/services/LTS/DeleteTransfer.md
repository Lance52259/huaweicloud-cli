# DeleteTransfer

该接口用于删除OBS转储，DIS转储，DMS转储。

- 云服务：LTS（LTS）
- 接口版本：v2
- 请求方式：`DELETE /v2/{{project_id}}/transfers`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --log_transfer_id
    required    string    query    日志转储ID。获取ID有3种方式： 1. 调用查询日志转储接口，返回值有日志转储ID  2. 调用新增日志转储接口，返回值有日志转储ID 3. 调用删除日志转储接口，返回值有日志转储ID
```

## 请求示例

```bash
hcloud LTS DeleteTransfer --cli-profile=profileName --project_id=value --log_transfer_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
