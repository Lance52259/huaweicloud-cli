# ListTasks

查询用户账户下的所有任务信息。

- 云服务：OMS（OMS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --group_id
    optional    string    query    迁移任务组group_id
  --limit
    optional    integer    query    查询返回迁移任务列表当前页面的数量，默认查询10条。
    最多返回100条迁移任务信息。
  --offset
    optional    integer    query    起始的任务序号，默认为0。
    取值大于等于0，取值为0时从第一条开始查询。
  --status
    optional    integer    query    迁移任务状态（无该参数时代表查询所有状态的任务）：
    1：等待调度
    2：正在执行
    3：停止
    4：失败
    5：成功
    7: 暂停中
  --task_name
    optional    string    query    任务名称，支持模糊查询。
    1.长度限制0~255
    2.不支持特殊字符
```

## 请求示例

1. 执行 `hcloud OMS ListTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OMS ListTasks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "group_id": "value",
    "limit": 1,
    "offset": 1,
    "status": 1,
    "task_name": "value"
  }
}
```

```bash
hcloud OMS ListTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tasks.[N].bandwidth_policy.[N].end
    string    流量控制结束时间，格式为“hh:mm”。例如“12:03”表示12时03分。
  tasks.[N].bandwidth_policy.[N].max_bandwidth
    integer    时段内允许的最大流量带宽，单位Byte/s，取值范围为>= 1048576Byte/s（相当于1MB/s）且<=209715200Byte/s（相当于200MB/s）。
  tasks.[N].bandwidth_policy.[N].start
    string    流量控制开始时间，格式为“hh:mm”。例如“12:03”表示12时03分。
  tasks.[N].complete_size
    integer    任务迁移完成大小（Byte）。
  tasks.[N].description
    string    任务描述，没有设置时为空字符串。
  tasks.[N].dst_node.bucket
    string    目的端桶的名称。
  tasks.[N].dst_node.region
    string    目的端桶所处的区域。
    
    请与Endpoint对应的区域保持一致。
  tasks.[N].dst_node.save_prefix
    string    目的端桶内路径前缀（拼接在对象key前面,组成新的key,拼接后不能超过1024个字符）。
  tasks.[N].enable_failed_object_recording
    boolean    是否记录失败对象。开启后，如果有迁移失败对象，会在目的端存储失败对象信息。
  tasks.[N].enable_metadata_migration
    boolean    是否启用元数据迁移，默认否。不启用时，为保证迁移任务正常运行，仍将为您迁移ContentType元数据。
  tasks.[N].enable_restore
    boolean    是否自动解冻归档数据，（由于对象存储解冻需要源端存储等待一定时间，开启自动解冻会对迁移速度有较大影响，建议先完成归档存储数据解冻后再启动迁移）。
    开启后，如果遇到归档类型数据，会自动解冻再进行迁移；关闭后，如果遇到归档类型的对象直接跳过相应对象，系统默认对象迁移失败并记录相关信息到失败对象列表中。
  tasks.[N].error_reason.error_code
    string    迁移失败的错误码。
  tasks.[N].error_reason.error_msg
    string    迁移失败的原因。
  tasks.[N].failed_num
    integer    迁移失败对象数量。
  tasks.[N].failed_object_record.result
    boolean    是否支持失败对象重传。
  tasks.[N].failed_object_record.list_file_key
    string    失败对象列表文件路径。
  tasks.[N].failed_object_record.error_code
    string    失败对象列表上传失败的错误码。
  tasks.[N].group_id
    string    迁移任务组ID，当任务由迁移任务组创建时会包含迁移任务组的id信息。
  tasks.[N].id
    integer    任务ID。
  tasks.[N].is_query_over
    boolean    迁移任务是否完成源端对象统计数据扫描。
  tasks.[N].left_time
    integer    任务剩余时间（毫秒）。
  tasks.[N].migrate_since
    integer    迁移指定时间（时间戳，毫秒），表示仅迁移在指定时间之后修改的源端待迁移对象。默认为0，表示不设置迁移指定时间。
  tasks.[N].migrate_speed
    integer    任务迁移速度（Byte/s）。
  tasks.[N].name
    string    任务名称。
  tasks.[N].progress
    number    任务进度，例如：0.522代表任务进度为52.2%，1代表任务进度为100%。
  tasks.[N].real_size
    integer    实际迁移对象总大小（Byte），忽略对象的大小不会统计在内。
  tasks.[N].skipped_num
    integer    迁移忽略对象数（存在以下两种情况会自动跳过：1.源端对象最后修改时间在迁移指定时间前；2.目的端已有该对象。）
  tasks.[N].src_node.bucket
    string    源端桶的名称。
  tasks.[N].src_node.cloud_type
    string    源端云服务提供商。
    
    可选值有AWS、Azure、Aliyun、Tencent、HuaweiCloud、QingCloud、KingsoftCloud、Baidu、Google、Qiniu、URLSource或者UCloud。默认值为Aliyun。
  tasks.[N].src_node.region
    string    源端桶所处的区域。
  tasks.[N].src_node.app_id
    string    腾讯云APPID，当源端为腾讯云时，会返回此参数。
  tasks.[N].src_node.object_key.[N]
    array<string>    任务类型为对象迁移任务时，表示待迁移对象名称；
    任务类型为前缀迁移任务时，表示待迁移前缀。
  tasks.[N].src_node.list_file.list_file_key
    string    对象列表文件或URL列表文件对象名。
  tasks.[N].src_node.list_file.obs_bucket
    string    存放对象列表文件的OBS桶名。
    
    请确保与目的端桶处于同一区域，否则将导致任务创建失败。
  tasks.[N].src_node.list_file.list_file_num
    string    存放对象列表文件的数量
  tasks.[N].start_time
    integer    任务启动时间（Unix时间戳，毫秒）。
  tasks.[N].status
    integer    任务状态。
    1：等待调度
    2：正在执行
    3：停止
    4：失败
    5：成功
    6：重试中
    7：暂停中
  tasks.[N].successful_num
    integer    迁移成功对象数量。
  tasks.[N].task_type
    string    任务类型，为空默认设置为object。
    list：对象列表迁移
    object：文件/文件夹迁移
    prefix：对象前缀迁移
    url_list: url对象列表
  tasks.[N].group_type
    string    分组类型
    NORMAL_TASK：一般迁移任务
    SYNC_TASK：同步任务所属迁移任务
    GROUP_TASK：任务组所属迁移任务
  tasks.[N].total_num
    integer    迁移任务对象总数量。
  tasks.[N].total_size
    integer    任务迁移总大小（Byte）。
  tasks.[N].total_time
    integer    任务总耗时（毫秒）。
  tasks.[N].smn_info.notify_result
    boolean    记录迁移任务执行完毕后SMN消息是否发送成功。
  tasks.[N].smn_info.notify_error_message
    string    记录SMN消息发送失败原因的错误码（迁移任务成功时为空）。
  tasks.[N].smn_info.topic_name
    string    SMN Topic的名称（SMN消息发送成功时为空）。
  tasks.[N].source_cdn.domain
    string    从指定域名获取对象。
  tasks.[N].source_cdn.protocol
    string    协议类型，支持http和https协议。
  tasks.[N].source_cdn.authentication_type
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
  tasks.[N].success_record_error_reason
    string    迁移成功对象列表记录失败错误码，记录成功时为空
  tasks.[N].skip_record_error_reason
    string    迁移忽略对象列表记录失败错误码,记录记录成功时为空。
  tasks.[N].object_overwrite_mode
    string    迁移前同名对象覆盖方式，用于迁移前判断源端与目的端有同名对象时，覆盖目的端或跳过迁移。默认SIZE_LAST_MODIFIED_COMPARISON_OVERWRITE。
    NO_OVERWRITE：不覆盖。迁移前源端对象与目的端对象同名时，不做对比直接跳过迁移。
    SIZE_LAST_MODIFIED_COMPARISON_OVERWRITE：大小/最后修改时间对比覆盖。默认配置。迁移前源端对象与目的端对象同名时，通过对比源端和目的端对象大小和最后修改时间，判断是否覆盖目的端，需满足源端/目的端对象的加密状态一致。源端与目的端同名对象大小不相同，或目的端对象的最后修改时间晚于源端对象的最后修改时间(源端较新)，覆盖目的端。 
    CRC64_COMPARISON_OVERWRITE：CRC64对比覆盖。目前仅支持华为/阿里/腾讯。迁移前源端对象与目的端对象同名时，通过对比源端和目的端对象元数据中CRC64值是否相同，判断是否覆盖目的端，需满足源端/目的端对象的加密状态一致。如果源端与目的端对象元数据中不存在CRC64值，则系统会默认使用SIZE_LAST_MODIFIED_COMPARISON_OVERWRITE(大小/最后修改时间对比覆盖)来对比进行覆盖判断。
    FULL_OVERWRITE：全覆盖。迁移前源端对象与目的端对象同名时，不做对比覆盖目的端。
  tasks.[N].dst_storage_policy
    string    目的端存储类型设置，当且仅当目的端为华为云OBS时需要，默认为标准存储
    STANDARD：华为云OBS标准存储
    IA：华为云OBS低频存储
    ARCHIVE：华为云OBS归档存储
    DEEP_ARCHIVE：华为云OBS深度归档存储
    SRC_STORAGE_MAPPING：保留源端存储类型，将源端存储类型映射为华为云OBS存储类型
  tasks.[N].consistency_check
    string    一致性校验方式，用于迁移前/后校验对象是否一致，所有校验方式需满足源端/目的端对象的加密状态一致，具体校验方式和校验结果可通过对象列表查看。默认size_last_modified。
    size_last_modified：默认配置。迁移前后，通过对比源端和目的端对象大小+最后修改时间，判断对象是否已存在或迁移后数据是否完整。源端与目的端同名对象大小相同，且目的端对象的最后修改时间不早于源端对象的最后修改时间，则代表该对象已存在/迁移成功。
    crc64：目前仅支持华为/阿里/腾讯。迁移前后，通过对比源端和目的端对象元数据中CRC64值是否相同，判断对象是否已存在/迁移完成。如果源端与目的端对象元数据中不存在CRC64值，则系统会默认使用大小/最后修改时间校验方式来校验。
    no_check：目前仅支持HTTP/HTTPS数据源。当源端对象无法通过标准http协议中content-length字段获取数据大小时，默认数据下载成功即迁移成功，不对数据做额外校验，且迁移时源端对象默认覆盖目的端同名对象。当源端对象能正常通过标准http协议中content-length字段获取数据大小时，则采用大小/最后修改时间校验方式来校验。
  tasks.[N].enable_requester_pays
    boolean    是否开启请求者付款，在启用后，请求者支付请求和数据传输费用。
  tasks.[N].obs_system
    string    OBS系统类型
    BUCKET：一般桶
    PFS：并行文件系统
  tasks.[N].task_priority
    string    HIGH：高优先级
    MEDIUM：中优先级
    LOW：低优先级
  count
    integer    满足查询条件的任务总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "tasks": [
    {
      "bandwidth_policy": [
        {
          "end": "23:59",
          "max_bandwidth": 0,
          "start": "00:00"
        }
      ],
      "complete_size": 0,
      "description": "test log",
      "dst_node": {
        "bucket": "dst_bucket",
        "region": "cn-north-1"
      },
      "enable_failed_object_recording": true,
      "enable_restore": false,
      "error_reason": {
        "error_code": "string",
        "error_msg": "string"
      },
      "failed_num": 0,
      "failed_object_record": {
        "error_code": "string",
        "list_file_key": "string",
        "result": true
      },
      "group_id": "string",
      "id": 0,
      "is_query_over": true,
      "left_time": 0,
      "migrate_since": 0,
      "migrate_speed": 0,
      "name": "string",
      "progress": 0,
      "real_size": 0,
      "skipped_num": 0,
      "smn_info": {
        "notify_error_message": "string",
        "notify_result": true,
        "topic_name": "string"
      },
      "source_cdn": {
        "authentication_type": "string",
        "domain": "xxx.xxx.xxx",
        "protocol": "http"
      },
      "src_node": {
        "app_id": "string",
        "bucket": "src_bucket",
        "cloud_type": "AWS",
        "list_file": {
          "list_file_key": "object_list_file.txt",
          "obs_bucket": "obs_bucket"
        },
        "object_key": [
          "string",
          "string"
        ],
        "region": "cn-north-1"
      },
      "start_time": 0,
      "status": 0,
      "successful_num": 0,
      "task_type": "list",
      "total_num": 0,
      "total_size": 0,
      "total_time": 0
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
