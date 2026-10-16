# ListTaskGroup

查询用户账户下的任务组信息

- 云服务：OMS（OMS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/taskgroups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    查询返回迁移组任务列表当前页面的数量，默认查询10条。 最多返回100条迁移任务信息。
  --offset
    optional    integer    query    起始的任务序号，默认为0。 取值大于等于0，取值为0时从第一条开始查询。
  --status
    optional    integer    query    迁移任务组状态（无该参数时代表查询所有状态的任务）
    0 – 等待中
    1 – 执行中/创建中
    2 – 监控任务执行
    3 – 暂停
    4 – 创建任务失败
    5 – 迁移失败
    6 – 迁移完成
    7 – 暂停中
    8 – 等待删除中
    9 – 删除
```

## 请求示例

```bash
hcloud OMS ListTaskGroup --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    满足查询条件的任务组总数
  taskgroups.[N].group_id
    string    任务组id
  taskgroups.[N].status
    integer    迁移组任务状态。
    0 – 等待中
    1 – 执行中/创建中
    2 – 监控任务执行
    3 – 暂停
    4 – 创建任务失败
    5 – 迁移失败
    6 – 迁移完成
    7 – 暂停中
    8 – 等待删除中
    9 – 删除
  taskgroups.[N].error_reason.error_code
    string    迁移失败的错误码。
  taskgroups.[N].error_reason.error_msg
    string    迁移失败的原因。
  taskgroups.[N].src_node.bucket
    string    源端桶的名称。
  taskgroups.[N].src_node.cloud_type
    string    源端云服务提供商。
    
    可选值有AWS、AZURE、ALIYUN、TENCENT、HUAWEICLOUD、QINGCLOUD、KINGSOFTCLOUD、BAIDU、QINIU、GOOGLE、URLSOURCE或者UCLOUD。默认值为ALIYUN。
  taskgroups.[N].src_node.region
    string    源端桶所处的区域。
  taskgroups.[N].src_node.app_id
    string    腾讯云APPID，当源端为腾讯云时，会返回此参数。
  taskgroups.[N].src_node.object_key.[N]
    array<string>    任务组类型为前缀迁移任务时，表示待迁移前缀。
  taskgroups.[N].src_node.list_file.list_file_key
    string    对象列表文件或URL列表文件对象名。
  taskgroups.[N].src_node.list_file.obs_bucket
    string    存放对象列表文件的OBS桶名。
    
    请确保与目的端桶处于同一区域，否则将导致任务创建失败。
  taskgroups.[N].src_node.list_file.list_file_num
    string    存放对象列表文件的数量
  taskgroups.[N].description
    string    任务组描述，不能超过255个字符，且不能包含^<>&"'等特殊字符。
  taskgroups.[N].dst_node.bucket
    string    目的端桶的名称。
  taskgroups.[N].dst_node.region
    string    目的端桶所处的区域。
  taskgroups.[N].dst_node.save_prefix
    string    目的端桶内路径前缀（拼接在对象key前面,组成新的key,拼接后不能超过1024个字符）。
  taskgroups.[N].enable_metadata_migration
    boolean    是否启用元数据迁移，默认否。不启用时，为保证迁移任务正常运行，仍将为您迁移ContentType元数据。
  taskgroups.[N].enable_failed_object_recording
    boolean    是否开启记录失败对象
  taskgroups.[N].enable_restore
    boolean    是否自动解冻归档数据，（由于对象存储解冻需要源端存储等待一定时间，开启自动解冻会对迁移速度有较大影响，建议先完成归档存储数据解冻后再启动迁移）。
    开启后，如果遇到归档类型数据，会自动解冻再进行迁移；关闭后，如果遇到归档类型的对象直接跳过相应对象，系统默认对象迁移失败并记录相关信息到失败对象列表中。
  taskgroups.[N].task_type
    string    任务类型，默认为PREFIX。
    LIST：对象列表迁移
    URL_LIST：URL列表迁移，
    PREFIX：对象前缀迁移
  taskgroups.[N].bandwidth_policy.[N].end
    string    流量控制结束时间，格式为“hh:mm”。例如“12:03”表示12时03分。
  taskgroups.[N].bandwidth_policy.[N].max_bandwidth
    integer    时段内允许的最大流量带宽，单位Byte/s，取值范围为>= 1048576Byte/s（相当于1MB/s）且<=209715200Byte/s（相当于200MB/s）。
  taskgroups.[N].bandwidth_policy.[N].start
    string    流量控制开始时间，格式为“hh:mm”。例如“12:03”表示12时03分。
  taskgroups.[N].smn_config.notify_result
    boolean    记录迁移任务执行完毕后SMN消息是否发送成功。
  taskgroups.[N].smn_config.notify_error_message
    string    记录SMN消息发送失败原因的错误码（迁移任务成功时为空）。
  taskgroups.[N].smn_config.topic_name
    string    SMN Topic的名称（SMN消息发送成功时为空）。
  taskgroups.[N].source_cdn.domain
    string    从指定域名获取对象。
  taskgroups.[N].source_cdn.protocol
    string    协议类型，支持http和https协议。
  taskgroups.[N].source_cdn.authentication_type
    string    鉴权类型:
    NONE：公开访问，无安全限制,
    QINIU_PRIVATE_AUTHENTICATION：七牛自定义URL签名,
    ALIYUN_OSS_A：阿里云  URL携带签名，简单通用,
    ALIYUN_OSS_B：阿里云  Header携带签名，用于API调用,
    ALIYUN_OSS_C：阿里云  STS临时安全令牌，最安全,
    KSYUN_PRIVATE_AUTHENTICATION：金山云  金山云自定义URL签名,
    AZURE_SAS_TOKEN：微软Azure  灵活安全的共享访问签名,
    TENCENT_COS_A:腾讯云  多次有效签名（不推荐）,
    TENCENT_COS_B:腾讯云  单次有效签名，安全性最高,
    TENCENT_COS_C:腾讯云  Header携带签名，用于API调用,
    TENCENT_COS_D:腾讯云  Header携带签名，用于API调用.
  taskgroups.[N].migrate_since
    integer    迁移指定时间（时间戳，毫秒），表示仅迁移在指定时间之后修改的源端待迁移对象。默认为0，表示不设置迁移指定时间。
  taskgroups.[N].migrate_speed
    integer    任务组迁移速度（Byte/s）
  taskgroups.[N].total_time
    integer    迁移任务组总耗时(毫秒)
  taskgroups.[N].start_time
    integer    迁移任务组的启动时间(Unix时间戳，毫秒)
  taskgroups.[N].total_task_num
    integer    任务组包含的迁移任务总数
  taskgroups.[N].create_task_num
    integer    已创建的迁移任务数
  taskgroups.[N].failed_task_num
    integer    失败的迁移任务数
  taskgroups.[N].complete_task_num
    integer    已完成的迁移任务数
  taskgroups.[N].paused_task_num
    integer    暂停的迁移任务数
  taskgroups.[N].executing_task_num
    integer    正在运行的迁移任务数
  taskgroups.[N].waiting_task_num
    integer    等待中的迁移任务数
  taskgroups.[N].total_num
    integer    迁移任务组包含的对象总数量
  taskgroups.[N].create_complete_num
    integer    已完成任务创建的对象总数量
  taskgroups.[N].success_num
    integer    成功的对象数量
  taskgroups.[N].fail_num
    integer    失败的对象数量
  taskgroups.[N].skip_num
    integer    忽略的对象数量
  taskgroups.[N].total_size
    integer    任务迁移总大小(Byte)
  taskgroups.[N].create_complete_size
    integer    已创建迁移任务包含的对象总大小(Byte)
  taskgroups.[N].complete_size
    integer    已迁移成功的对象总大小(Byte)
  taskgroups.[N].failed_object_record.result
    boolean    是否支持失败对象重传。
  taskgroups.[N].failed_object_record.list_file_key
    string    失败对象列表文件路径。
  taskgroups.[N].failed_object_record.error_code
    string    失败对象列表上传失败的错误码。
  taskgroups.[N].object_overwrite_mode
    string    迁移前同名对象覆盖方式，用于迁移前判断源端与目的端有同名对象时，覆盖目的端或跳过迁移。默认SIZE_LAST_MODIFIED_COMPARISON_OVERWRITE。
    NO_OVERWRITE：不覆盖。迁移前源端对象与目的端对象同名时，不做对比直接跳过迁移。
    SIZE_LAST_MODIFIED_COMPARISON_OVERWRITE：大小/最后修改时间对比覆盖。默认配置。迁移前源端对象与目的端对象同名时，通过对比源端和目的端对象大小和最后修改时间，判断是否覆盖目的端，需满足源端/目的端对象的加密状态一致。源端与目的端同名对象大小不相同，或目的端对象的最后修改时间晚于源端对象的最后修改时间(源端较新)，覆盖目的端。 
    CRC64_COMPARISON_OVERWRITE：CRC64对比覆盖。目前仅支持华为/阿里/腾讯。迁移前源端对象与目的端对象同名时，通过对比源端和目的端对象元数据中CRC64值是否相同，判断是否覆盖目的端，需满足源端/目的端对象的加密状态一致。如果源端与目的端对象元数据中不存在CRC64值，则系统会默认使用SIZE_LAST_MODIFIED_COMPARISON_OVERWRITE(大小/最后修改时间对比覆盖)来对比进行覆盖判断。
    FULL_OVERWRITE：全覆盖。迁移前源端对象与目的端对象同名时，不做对比覆盖目的端。
  taskgroups.[N].dst_storage_policy
    string    目的端存储类型设置，当且仅当目的端为华为云OBS时需要，默认为标准存储
    STANDARD：华为云OBS标准存储
    IA：华为云OBS低频存储
    ARCHIVE：华为云OBS归档存储
    DEEP_ARCHIVE：华为云OBS深度归档存储
    SRC_STORAGE_MAPPING：保留源端存储类型，将源端存储类型映射为华为云OBS存储类型
  taskgroups.[N].consistency_check
    string    一致性校验方式，用于迁移前/后校验对象是否一致，所有校验方式需满足源端/目的端对象的加密状态一致，具体校验方式和校验结果可通过对象列表查看。默认size_last_modified。
    size_last_modified：默认配置。迁移前后，通过对比源端和目的端对象大小+最后修改时间，判断对象是否已存在或迁移后数据是否完整。源端与目的端同名对象大小相同，且目的端对象的最后修改时间不早于源端对象的最后修改时间，则代表该对象已存在/迁移成功。
    crc64：目前仅支持华为/阿里/腾讯。迁移前后，通过对比源端和目的端对象元数据中CRC64值是否相同，判断对象是否已存在/迁移完成。如果源端与目的端对象元数据中不存在CRC64值，则系统会默认使用大小/最后修改时间校验方式来校验。
    no_check：目前仅支持HTTP/HTTPS数据源。当源端对象无法通过标准http协议中content-length字段获取数据大小时，默认数据下载成功即迁移成功，不对数据做额外校验，且迁移时源端对象默认覆盖目的端同名对象。当源端对象能正常通过标准http协议中content-length字段获取数据大小时，则采用大小/最后修改时间校验方式来校验。
  taskgroups.[N].obs_system
    string    OBS系统类型
    BUCKET：一般桶
    PFS：并行文件系统
  taskgroups.[N].enable_requester_pays
    boolean    是否开启请求者付款，在启用后，请求者支付请求和数据传输费用。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 353,
  "taskgroups": [
    {
      "bandwidth_policy": [],
      "complete_size": 2469022100,
      "complete_task_num": null,
      "consistency_check": "size_last_modified",
      "create_complete_num": null,
      "create_complete_size": null,
      "create_task_num": null,
      "description": "",
      "dst_node": {
        "bucket": "test-l30022277",
        "region": "cn-north-7",
        "save_prefix": ""
      },
      "enable_failed_object_recording": true,
      "enable_metadata_migration": false,
      "enable_requester_pays": false,
      "enable_restore": false,
      "error_reason": null,
      "executing_task_num": null,
      "fail_num": 0,
      "failed_object_record": {
        "error_code": null,
        "list_file_key": null,
        "result": null
      },
      "failed_task_num": null,
      "group_id": "9dd98a5e-7ea3-4d80-abff-4c23914313e4",
      "migrate_since": 0,
      "migrate_speed": 0,
      "object_overwrite_mode": "SIZE_LAST_MODIFIED_COMPARISON_OVERWRITE",
      "paused_task_num": null,
      "skip_num": 0,
      "smn_config": null,
      "source_cdn": null,
      "src_node": {
        "app_id": "1254563210",
        "bucket": "api-auto-test",
        "cloud_type": "TENCENT",
        "list_file": null,
        "object_key": [
          "test"
        ],
        "region": "ap-beijing"
      },
      "start_time": 1663654062461,
      "status": 6,
      "success_num": 6,
      "task_type": "PREFIX",
      "total_num": 6,
      "total_size": 2469022100,
      "total_task_num": null,
      "total_time": 973657,
      "waiting_task_num": null
    },
    {
      "bandwidth_policy": [],
      "complete_size": 1205,
      "complete_task_num": null,
      "consistency_check": "size_last_modified",
      "create_complete_num": null,
      "create_complete_size": null,
      "create_task_num": null,
      "description": "",
      "dst_node": {
        "bucket": "assess-bucket-1",
        "region": "cn-north-7",
        "save_prefix": ""
      },
      "enable_failed_object_recording": true,
      "enable_metadata_migration": false,
      "enable_requester_pays": false,
      "enable_restore": false,
      "error_reason": null,
      "executing_task_num": null,
      "fail_num": 0,
      "failed_object_record": {
        "error_code": null,
        "list_file_key": null,
        "result": null
      },
      "failed_task_num": null,
      "group_id": "2597fc69-af30-4411-b59d-b37857b69792",
      "migrate_since": 0,
      "migrate_speed": 0,
      "object_overwrite_mode": "SIZE_LAST_MODIFIED_COMPARISON_OVERWRITE",
      "paused_task_num": null,
      "skip_num": 1,
      "smn_config": null,
      "source_cdn": null,
      "src_node": {
        "app_id": "",
        "bucket": "test-retry",
        "cloud_type": "HUAWEICLOUD",
        "list_file": null,
        "object_key": [
          "%21"
        ],
        "region": "cn-north-7"
      },
      "start_time": 1663340552910,
      "status": 6,
      "success_num": 0,
      "task_type": "PREFIX",
      "total_num": 1,
      "total_size": 1205,
      "total_task_num": null,
      "total_time": 43440,
      "waiting_task_num": null
    },
    {
      "bandwidth_policy": [],
      "complete_size": 954329692,
      "complete_task_num": null,
      "consistency_check": "size_last_modified",
      "create_complete_num": null,
      "create_complete_size": null,
      "create_task_num": null,
      "description": "",
      "dst_node": {
        "bucket": "assess-bucket-1",
        "region": "cn-north-7",
        "save_prefix": ""
      },
      "enable_failed_object_recording": true,
      "enable_metadata_migration": false,
      "enable_requester_pays": false,
      "enable_restore": false,
      "error_reason": null,
      "executing_task_num": null,
      "fail_num": 99020,
      "failed_object_record": {
        "error_code": null,
        "list_file_key": "oms/task_group/d85ed5a8-61a1-492f-a146-2fd092dc37cf/failed_object_lists/",
        "result": true
      },
      "failed_task_num": null,
      "group_id": "d85ed5a8-61a1-492f-a146-2fd092dc37cf",
      "migrate_since": 0,
      "migrate_speed": 0,
      "object_overwrite_mode": "SIZE_LAST_MODIFIED_COMPARISON_OVERWRITE",
      "paused_task_num": null,
      "skip_num": 0,
      "smn_config": null,
      "source_cdn": null,
      "src_node": {
        "app_id": "",
        "bucket": "assess-bucket-1",
        "cloud_type": "HUAWEICLOUD",
        "list_file": null,
        "object_key": [
          ""
        ],
        "region": "cn-north-7"
      },
      "start_time": 1663070894867,
      "status": 5,
      "success_num": 0,
      "task_type": "PREFIX",
      "total_num": 99020,
      "total_size": 954329692,
      "total_task_num": null,
      "total_time": 4047612,
      "waiting_task_num": null
    },
    {
      "bandwidth_policy": [],
      "complete_size": 0,
      "complete_task_num": null,
      "consistency_check": "size_last_modified",
      "create_complete_num": null,
      "create_complete_size": null,
      "create_task_num": null,
      "description": "",
      "dst_node": {
        "bucket": "test-l30022277",
        "region": "cn-north-7",
        "save_prefix": ""
      },
      "enable_failed_object_recording": true,
      "enable_metadata_migration": false,
      "enable_requester_pays": false,
      "enable_restore": false,
      "error_reason": null,
      "executing_task_num": null,
      "fail_num": 0,
      "failed_object_record": {
        "error_code": null,
        "list_file_key": null,
        "result": null
      },
      "failed_task_num": null,
      "group_id": "2a84320a-eddb-4413-9b12-a0251aae0f3e",
      "migrate_since": 0,
      "migrate_speed": 0,
      "object_overwrite_mode": "SIZE_LAST_MODIFIED_COMPARISON_OVERWRITE",
      "paused_task_num": null,
      "skip_num": 1,
      "smn_config": null,
      "source_cdn": null,
      "src_node": {
        "app_id": "",
        "bucket": "api-test",
        "cloud_type": "UCLOUD",
        "list_file": null,
        "object_key": [
          "test"
        ],
        "region": "cn-bj"
      },
      "start_time": 1662725286648,
      "status": 6,
      "success_num": 5,
      "task_type": "PREFIX",
      "total_num": 6,
      "total_size": 0,
      "total_task_num": null,
      "total_time": 63228,
      "waiting_task_num": null
    },
    {
      "bandwidth_policy": [],
      "complete_size": 2469022100,
      "complete_task_num": null,
      "consistency_check": "size_last_modified",
      "create_complete_num": null,
      "create_complete_size": null,
      "create_task_num": null,
      "description": "",
      "dst_node": {
        "bucket": "test-l30022277",
        "region": "cn-north-7",
        "save_prefix": ""
      },
      "enable_failed_object_recording": true,
      "enable_metadata_migration": false,
      "enable_requester_pays": false,
      "enable_restore": false,
      "error_reason": null,
      "executing_task_num": null,
      "fail_num": 0,
      "failed_object_record": {
        "error_code": null,
        "list_file_key": null,
        "result": null
      },
      "failed_task_num": null,
      "group_id": "64bca3b2-6ccc-4ca4-8394-17d3c7bdf871",
      "migrate_since": 0,
      "migrate_speed": 0,
      "object_overwrite_mode": "SIZE_LAST_MODIFIED_COMPARISON_OVERWRITE",
      "paused_task_num": null,
      "skip_num": 0,
      "smn_config": null,
      "source_cdn": null,
      "src_node": {
        "app_id": "1254563210",
        "bucket": "api-auto-test",
        "cloud_type": "TENCENT",
        "list_file": null,
        "object_key": [
          "test"
        ],
        "region": "ap-beijing"
      },
      "start_time": 1662725057215,
      "status": 6,
      "success_num": 6,
      "task_type": "PREFIX",
      "total_num": 6,
      "total_size": 2469022100,
      "total_task_num": null,
      "total_time": 553999,
      "waiting_task_num": null
    },
    {
      "bandwidth_policy": [],
      "complete_size": 31840,
      "complete_task_num": null,
      "consistency_check": "size_last_modified",
      "create_complete_num": null,
      "create_complete_size": null,
      "create_task_num": null,
      "description": "",
      "dst_node": {
        "bucket": "test-l30022277",
        "region": "cn-north-7",
        "save_prefix": ""
      },
      "enable_failed_object_recording": true,
      "enable_metadata_migration": false,
      "enable_requester_pays": false,
      "enable_restore": false,
      "error_reason": null,
      "executing_task_num": null,
      "fail_num": 0,
      "failed_object_record": {
        "error_code": null,
        "list_file_key": null,
        "result": null
      },
      "failed_task_num": null,
      "group_id": "4c019e94-9ac1-4cd6-b404-982816b20c2f",
      "migrate_since": 0,
      "migrate_speed": 0,
      "object_overwrite_mode": "SIZE_LAST_MODIFIED_COMPARISON_OVERWRITE",
      "paused_task_num": null,
      "skip_num": 0,
      "smn_config": null,
      "source_cdn": null,
      "src_node": {
        "app_id": "",
        "bucket": "api-auto-hangzhou",
        "cloud_type": "ALIYUN",
        "list_file": null,
        "object_key": [
          "test"
        ],
        "region": "cn-hangzhou"
      },
      "start_time": 1662723650469,
      "status": 6,
      "success_num": 3,
      "task_type": "PREFIX",
      "total_num": 3,
      "total_size": 31840,
      "total_task_num": null,
      "total_time": 33279,
      "waiting_task_num": null
    },
    {
      "bandwidth_policy": [],
      "complete_size": 94864941,
      "complete_task_num": null,
      "consistency_check": "size_last_modified",
      "create_complete_num": null,
      "create_complete_size": null,
      "create_task_num": null,
      "description": "",
      "dst_node": {
        "bucket": "assess-bucket-1",
        "region": "cn-north-7",
        "save_prefix": ""
      },
      "enable_failed_object_recording": true,
      "enable_metadata_migration": false,
      "enable_requester_pays": false,
      "enable_restore": false,
      "error_reason": null,
      "executing_task_num": null,
      "fail_num": 0,
      "failed_object_record": {
        "error_code": null,
        "list_file_key": null,
        "result": null
      },
      "failed_task_num": null,
      "group_id": "5f5dd578-a3a6-4324-ad64-647a38ffb395",
      "migrate_since": 0,
      "migrate_speed": 0,
      "object_overwrite_mode": "SIZE_LAST_MODIFIED_COMPARISON_OVERWRITE",
      "paused_task_num": null,
      "skip_num": 0,
      "smn_config": null,
      "source_cdn": null,
      "src_node": {
        "app_id": "",
        "bucket": "api-auto-test",
        "cloud_type": "BAIDU",
        "list_file": null,
        "object_key": [
          "test"
        ],
        "region": "bj"
      },
      "start_time": 1662722500472,
      "status": 6,
      "success_num": 15,
      "task_type": "PREFIX",
      "total_num": 15,
      "total_size": 94864941,
      "total_task_num": null,
      "total_time": 53427,
      "waiting_task_num": null
    },
    {
      "bandwidth_policy": [],
      "complete_size": 1847919442,
      "complete_task_num": null,
      "consistency_check": "size_last_modified",
      "create_complete_num": null,
      "create_complete_size": null,
      "create_task_num": null,
      "description": "",
      "dst_node": {
        "bucket": "oms-onebox-lqm",
        "region": "cn-north-7",
        "save_prefix": ""
      },
      "enable_failed_object_recording": true,
      "enable_metadata_migration": false,
      "enable_requester_pays": false,
      "enable_restore": false,
      "error_reason": null,
      "executing_task_num": null,
      "fail_num": 0,
      "failed_object_record": {
        "error_code": null,
        "list_file_key": null,
        "result": null
      },
      "failed_task_num": null,
      "group_id": "912e951b-ae19-4f65-bb94-c889601d8a43",
      "migrate_since": 0,
      "migrate_speed": 0,
      "object_overwrite_mode": "SIZE_LAST_MODIFIED_COMPARISON_OVERWRITE",
      "paused_task_num": null,
      "skip_num": 0,
      "smn_config": null,
      "source_cdn": null,
      "src_node": {
        "app_id": "",
        "bucket": "assess-bucket-1",
        "cloud_type": "HUAWEICLOUD",
        "list_file": null,
        "object_key": [
          ""
        ],
        "region": "cn-north-7"
      },
      "start_time": 1662640213374,
      "status": 6,
      "success_num": 99052,
      "task_type": "PREFIX",
      "total_num": 99052,
      "total_size": 1847919442,
      "total_task_num": null,
      "total_time": 590588,
      "waiting_task_num": null
    },
    {
      "bandwidth_policy": [],
      "complete_size": 0,
      "complete_task_num": null,
      "consistency_check": "size_last_modified",
      "create_complete_num": null,
      "create_complete_size": null,
      "create_task_num": null,
      "description": "",
      "dst_node": {
        "bucket": "zzww",
        "region": "cn-north-7",
        "save_prefix": ""
      },
      "enable_failed_object_recording": true,
      "enable_metadata_migration": false,
      "enable_requester_pays": false,
      "enable_restore": false,
      "error_reason": null,
      "executing_task_num": null,
      "fail_num": 1,
      "failed_object_record": {
        "error_code": null,
        "list_file_key": "oms/task_group/398b5845-b180-47a1-a7c9-56f051ed3f34/failed_object_lists/",
        "result": true
      },
      "failed_task_num": null,
      "group_id": "398b5845-b180-47a1-a7c9-56f051ed3f34",
      "migrate_since": 0,
      "migrate_speed": 0,
      "object_overwrite_mode": "SIZE_LAST_MODIFIED_COMPARISON_OVERWRITE",
      "paused_task_num": null,
      "skip_num": 0,
      "smn_config": null,
      "source_cdn": null,
      "src_node": {
        "app_id": "",
        "bucket": "hw-src",
        "cloud_type": "HUAWEICLOUD",
        "list_file": null,
        "object_key": [
          "gd.jpg"
        ],
        "region": "cn-north-7"
      },
      "start_time": 1662369530210,
      "status": 5,
      "success_num": 0,
      "task_type": "PREFIX",
      "total_num": 1,
      "total_size": 3528,
      "total_task_num": null,
      "total_time": 709891300,
      "waiting_task_num": null
    },
    {
      "bandwidth_policy": [],
      "complete_size": 155,
      "complete_task_num": null,
      "consistency_check": "size_last_modified",
      "create_complete_num": null,
      "create_complete_size": null,
      "create_task_num": null,
      "description": "",
      "dst_node": {
        "bucket": "test-l30022277",
        "region": "cn-north-7",
        "save_prefix": ""
      },
      "enable_failed_object_recording": true,
      "enable_metadata_migration": false,
      "enable_requester_pays": false,
      "enable_restore": false,
      "error_reason": null,
      "executing_task_num": null,
      "fail_num": 0,
      "failed_object_record": {
        "error_code": null,
        "list_file_key": null,
        "result": null
      },
      "failed_task_num": null,
      "group_id": "494cad85-cbe5-4d62-8e70-e4f0e847e39c",
      "migrate_since": 0,
      "migrate_speed": 0,
      "object_overwrite_mode": "SIZE_LAST_MODIFIED_COMPARISON_OVERWRITE",
      "paused_task_num": null,
      "skip_num": 2,
      "smn_config": null,
      "source_cdn": null,
      "src_node": {
        "app_id": "",
        "bucket": "test-l30022277-src",
        "cloud_type": "HUAWEICLOUD",
        "list_file": null,
        "object_key": [
          "test"
        ],
        "region": "cn-north-7"
      },
      "start_time": 1661928705453,
      "status": 6,
      "success_num": 0,
      "task_type": "PREFIX",
      "total_num": 2,
      "total_size": 155,
      "total_task_num": null,
      "total_time": 33513,
      "waiting_task_num": null
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
