# ListWdrSnapshotsCollectResults

查询GaussDB实例的WDR快照采集结果。调用客户端侧要进行OBS和APIG的host配置，确保能正常访问OBS桶。
注意，最多支持查询3天内的结果数据。结果中的报告下载链接，有效时间为30分钟，过期将无法下载。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/wdr-snapshots`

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
      例如北京时间偏移显示为+0800，end_time=2024-03-16T17:20:33+0800传参时编码为end_time=2024-03-16T17:20:33%2B0800。
    **约束限制**:
      不涉及。
    **取值范围**:
      不涉及。
    **默认取值**:
      不涉及。
  --job_end_time
    optional    string    query    **参数解释**:
      采集任务创建时间终点。可查询任务创建时间小于等于该时间终点的任务结果。格式为“yyyy-mm-ddThh:mm:ssZ”。其中，T指某个时间的开始；Z指时区偏移量。时区中的+号需要进行URL编码，编码为%2B，时区中的-号无需编码。例如，北京时间偏移显示为+0800，job_end_time=2024-03-16T17:20:33+0800，传参时编码为job_end_time=2024-03-16T17:20:33%2B0800。
    **约束限制**:
      不涉及。
    **取值范围**:
      不涉及。
    **默认取值**:
      不涉及。
  --job_id
    optional    string    query    **参数解释**:
      任务ID。正确填写后，可查询指定任务对应的快照报告采集结果。不支持模糊匹配，需填写完整的任务ID。
    **约束限制**:
      不涉及。
    **取值范围**:
      不涉及。
    **默认取值**:
      不涉及。
  --job_start_time
    optional    string    query    **参数解释**:
      采集任务创建时间起点。可查询任务创建时间大于等于该时间起点的任务结果。格式为“yyyy-mm-ddThh:mm:ssZ”。其中，T指某个时间的开始；Z指时区偏移量。时区中的+号需要进行URL编码，编码为%2B，时区中的-号无需编码。例如，北京时间偏移显示为+0800，job_start_time=2024-03-15T17:20:33+0800传参时编码为job_start_time=2024-03-15T17:20:33%2B0800。
    **约束限制**:
      不涉及。
    **取值范围**:
      不涉及。
    **默认取值**:
      不涉及。
  --limit
    optional    integer    query    **参数解释**:
      查询记录数。，
    **约束限制**:
      不涉及。
    **取值范围**:
      不能为负数，最小值为1，最大值为100。
    **默认取值**:
      默认为10。
  --offset
    optional    integer    query    **参数解释**:
    索引位置，偏移量。
    **约束限制**:
      不涉及。
    **取值范围**:
      必须为数字，不能为负数。
    **默认取值**:
      默认为0。
  --start_time
    optional    string    query    **参数解释**:
      查询开始时间。格式为“yyyy-mm-ddThh:mm:ssZ”。其中，T指某个时间的开始，Z指时区偏移量，时区中的+号需要进行URL编码，编码为%2B，时区中的-号无需编码。
      例如北京时间偏移显示为+0800，start_time=2024-03-15T17:20:33+0800传参时编码为start_time=2024-03-15T17:20:33%2B0800。
    **约束限制**:
      不涉及。
    **取值范围**:
      不涉及。
    **默认取值**:
      不涉及。
  --status
    optional    string    query    **参数解释**:
    任务采集状态。填写后，可查询对应采集状态的任务结果。
    **约束限制**:
    不支持模糊匹配，区分大小写，请填写完整的合法状态值。
    **取值范围**:
    - EXPORTING：采集中。
    - SUCCESS：采集成功。
    - FAILED：采集失败。
    
    **默认取值**:
      不涉及。
  --wdr_type
    optional    string    query    **参数解释**:
    填写后，可查询对应采集类型的任务结果。
    **约束限制**:
    不支持模糊匹配，区分大小写，请填写完整的合法枚举值。
    **取值范围**:
    - cluster：实例级。
    - component：组件级。
    - pdb：租户级。
    
    **默认取值**:
      不涉及。
```

## 请求示例

1. 执行 `hcloud GaussDBforopenGauss ListWdrSnapshotsCollectResults --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss ListWdrSnapshotsCollectResults --skeleton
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
    "job_end_time": "value",
    "job_id": "value",
    "job_start_time": "value",
    "limit": 1,
    "offset": 1,
    "start_time": "value",
    "status": "value",
    "wdr_type": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss ListWdrSnapshotsCollectResults --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    **参数解释**：
    总记录数。
    **取值范围**：
    不涉及。
  wdr_snapshots.[N].job_id
    string    **参数解释**：
    任务ID。
    **取值范围**：
    不涉及。
  wdr_snapshots.[N].wdr_type
    string    **参数解释**：
    采集类型。
    **取值范围**：
    - 实例级则为cluster。
    - 组件级则为component。
  wdr_snapshots.[N].file_size
    integer    **参数解释**：
    文件大小单位kb。当status为SUCCESS时，该值不为空。
    **取值范围**：
    不涉及。
  wdr_snapshots.[N].start_time
    string    **参数解释**：
    下发采集时填写的开始snapshot时间。格式为“yyyy-mm-ddThh:mm:ssZ”。其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
    **取值范围**：
    不涉及。
  wdr_snapshots.[N].end_time
    string    **参数解释**：
    下发采集时填写的结束snapshot时间。格式为“yyyy-mm-ddThh:mm:ssZ”。其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
    **取值范围**：
    不涉及。
  wdr_snapshots.[N].download_url
    string    **参数解释**：
    报告下载链接，有效时间为30分钟。当status为SUCCESS时，该值不为空。
    **取值范围**：
    不涉及。
  wdr_snapshots.[N].status
    string    **参数解释**：
    采集状态。
    **取值范围**:
    - SUCCESS：采集成功。
    - FAILED：采集失败。
    - EXPORTING：采集中。
  wdr_snapshots.[N].notes
    string    **参数解释**：
    备注。采集类型为组件级时，内容包括采集的组件ID。
    **取值范围**：
    不涉及。
  wdr_snapshots.[N].job_create_time
    string    **参数解释**：
    WDR报告生成任务的创建时间。格式为“yyyy-mm-ddThh:mm:ssZ”。其中，T指某个时间的开始，Z指时区偏移量，当前时间固定为+0时区。例如，"2025-07-08T10:57:59+0000"。
    **取值范围**：
    不涉及。
  wdr_snapshots.[N].start_snapshot_id
    string    **参数解释**：
    用于生成WDR报告的第一个对比快照ID。例如："20024"。只针对使用报告生成模式为对比快照ID（mode=snapshot_id）的采集任务生效；如果该任务使用的是时间区间查询方式（mode=time_range），则该字段为空。
    **取值范围**：
    不涉及。
  wdr_snapshots.[N].end_snapshot_id
    string    **参数解释**：
    用于生成WDR报告的第二个对比快照ID。例如："20025"。只针对使用报告生成模式为对比快照ID（mode=snapshot_id）的采集任务生效；如果该任务使用的是时间区间查询方式（mode=time_range）来生成的，则该字段为空。
    **取值范围**：
    不涉及。
  wdr_snapshots.[N].file_name
    string    **参数解释**：
    WDR报告临时文件名称。
    **取值范围**：
    不涉及。
  wdr_snapshots.[N].file_path
    string    **参数解释**：
    WDR报告临时文件保存路径。
    **取值范围**：
    不涉及。
  wdr_snapshots.[N].obs_bucket.name
    string    **参数解释**：
    OBS桶名称。
    **取值范围**：
    不涉及。
  wdr_snapshots.[N].obs_bucket.type
    string    **参数解释**：
    OBS桶类型。
    **取值范围**：
    - common：公共桶。
    - aps：智能运维专用桶。
  wdr_snapshots.[N].obs_bucket.url
    string    **参数解释**：
    OBS服务访问地址。
    **取值范围**：
    不涉及。
  wdr_snapshots.[N].obs_bucket.port
    integer    **参数解释**：
    OBS服务端口号。
    **取值范围**：
    不涉及。
  wdr_snapshots.[N].obs_bucket.domain_id
    string    **参数解释**：
    最终租户ID。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "total_count": 1,
  "wdr_snapshots": [
    {
      "download_url": "https://obs.cn-xianhz-1.myhuaweicloud.com:443/dbsbucket.cn.xianhz.1.078ed4a64e00d4ae0fabc00f65551980/3db8d2ef74fc43c690846615e3a2561ain14_654a9dc85c8c4b7f9a03d4e800ff4731no14_force_switch_log1671865548916?AWSAccessKeyId=SPDYAHNWGSHIDCNRI7UJ\u0026Expires=1672038145\u0026response-cache-control=no-cache%2Cno-store\u0026Signature=OjNtzxHcR9WqTFlcHByNU1KL7y8%3D",
      "end_time": "2024-02-27T04:31:40+0000",
      "file_size": 1024,
      "job_id": "56c196275a9a59f6c4c047414d64a5a7",
      "notes": "dn_6001,dn_6002",
      "start_time": "2024-02-23T08:31:16+0000",
      "status": "SUCCESS",
      "wdr_type": "component"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
