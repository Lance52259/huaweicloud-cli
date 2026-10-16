# ListAspInfos

查询ASP采集结果。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/asp`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**:
    语言。
    **约束限制**:
    不涉及。
    **取值范围**:
    - zh-cn 
    - en-us
    
    **默认取值**:
    en-us
  --instance_id
    required    string    path    **参数解释**:
    实例ID，此参数是用户创建实例的唯一标识。
    **约束限制**:
    不涉及。
    **取值范围**:
    只能由英文字母、数字组成，且长度为36个字符。
    **默认取值**:
    不涉及。
  --end_time
    optional    string    query    **参数解释**:
    查询结束时间。格式为“yyyy-mm-ddThh:mm:ssZ”。其中，T指某个时间的开始，Z指时区偏移量，时区中的+号需要进行URL编码，编码为%2B，时区中的-号无需编码。
    例如北京时间偏移显示为+0800，start_time=2024-03-16T17:20:33+0800传参时编码为start_time=2024-03-16T17:20:33%2B0800。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --job_id
    optional    string    query    **参数解释**:
    采集任务ID。填写下发asp采集接口返回的job_id，则可过滤查询对应采集任务的结果。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --limit
    optional    integer    query    **参数解释**:
    查询记录数。
    **约束限制**:
    不涉及。
    **取值范围**:
    [1，100]
    **默认取值**:
    默认为10。
  --offset
    optional    integer    query    **参数解释**:
    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询。
    **约束限制**:
    不涉及。
    **取值范围**:
    [0，2^31-1]
    **默认取值**:
    默认为0（偏移0条数据，表示从第一条数据开始查询）。
  --start_time
    optional    string    query    **参数解释**:
    查询开始时间。格式为“yyyy-mm-ddThh:mm:ssZ”。其中，T指某个时间的开始，Z指时区偏移量，时区中的+号需要进行URL编码，编码为%2B，时区中的-号无需编码。
    例如北京时间偏移显示为+0800，start_time=2024-03-16T17:20:33+0800传参时编码为start_time=2024-03-16T17:20:33%2B0800。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
```

## 请求示例

1. 执行 `hcloud GaussDBforopenGauss ListAspInfos --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss ListAspInfos --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "job_id": "value",
    "limit": 1,
    "offset": 1,
    "start_time": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss ListAspInfos --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  asp.[N].job_id
    string    **参数解释**:
    任务ID。
    **取值范围**:
    不涉及。
  asp.[N].file_size
    integer    **参数解释**:
    文件大小单位KB。
    **取值范围**:
    当status为SUCCESS时，该值不为空。
  asp.[N].start_time
    string    **参数解释**:
    开始采集时间。
    格式为“yyyy-mm-ddThh:mm:ssZ”。
    其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
    **取值范围**:
    不涉及。
  asp.[N].end_time
    string    **参数解释**:
    结束采集时间。
    格式为“yyyy-mm-ddThh:mm:ssZ”。
    其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
    **取值范围**:
    不涉及。
  asp.[N].download_url
    string    **参数解释**:
    报告下载链接，有效时间为30分钟。
    **取值范围**:
    当status为SUCCESS时，该值不为空。
  asp.[N].status
    string    **参数解释**:
    采集状态。
    **取值范围**:
    - SUCCESS：成功。
    - FAILED：失败。
    - EXPORTING：采集中。
  total_count
    integer    **参数解释**:
    总记录数。
    **取值范围**:
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "asp": [
    {
      "download_url": "https://obs.cn-xianhz-1.myhuaweicloud.com:443/dbsbucket.cn.xianhz.1.078ed4a64e00d4ae0fabc00f65551980/3db8d2ef74fc43c690846615e3a2561ain14_654a9dc85c8c4b7f9a03d4e800ff4731no14_force_switch_log1671865548916?AWSAccessKeyId=SPDYAHNWGSHIDCNRI7UJ\u0026Expires=1672038145\u0026response-cache-control=no-cache%2Cno-store\u0026Signature=OjNtzxHcR9WqTFlcHByNU1KL7y8%3D",
      "end_time": "2023-08-01T15:32:11+0000",
      "file_size": 1024,
      "job_id": "56c196275a9a59f6c4c047414d64a5a7",
      "start_time": "2023-07-24T18:38:10+0000",
      "status": "SUCCESS"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
