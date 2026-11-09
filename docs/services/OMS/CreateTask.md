# CreateTask

创建迁移任务，创建成功后，任务会被自动启动，不需要额外调用启动任务命令。

- 云服务：OMS（OMS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/tasks`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --dst_node.ak
    required    string    body    目的端桶的AK（最大长度100个字符）。
  --dst_node.bucket
    required    string    body    目的端桶的名称。
  --dst_node.region
    required    string    body    目的端桶所处的区域。
    
    请与Endpoint对应的区域保持一致。
  --dst_node.sk
    required    string    body    目的端桶的SK（最大长度100个字符）。
  --bandwidth_policy.[N].end
    optional    string    body    流量控制结束时间，格式为“hh:mm”。例如“12:03”表示12时03分。
  --bandwidth_policy.[N].max_bandwidth
    optional    integer    body    时段内允许的最大流量带宽，单位Byte/s，取值范围为>= 1048576Byte/s（相当于1MB/s）且<=209715200Byte/s（相当于200MB/s）。
  --bandwidth_policy.[N].start
    optional    string    body    流量控制开始时间，格式为“hh:mm”。例如“12:03”表示12时03分。
  --consistency_check
    optional    string    body    一致性校验方式，用于迁移前/后校验对象是否一致，所有校验方式需满足源端/目的端对象的加密状态一致，具体校验方式和校验结果可通过对象列表查看。默认size_last_modified。
    size_last_modified：默认配置。迁移前后，通过对比源端和目的端对象大小+最后修改时间，判断对象是否已存在或迁移后数据是否完整。源端与目的端同名对象大小相同，且目的端对象的最后修改时间不早于源端对象的最后修改时间，则代表该对象已存在/迁移成功。
    crc64：目前仅支持华为/阿里/腾讯。迁移前后，通过对比源端和目的端对象元数据中CRC64值是否相同，判断对象是否已存在/迁移完成。如果源端与目的端对象元数据中不存在CRC64值，则系统会默认使用大小/最后修改时间校验方式来校验。
    no_check：目前仅支持HTTP/HTTPS数据源。当源端对象无法通过标准http协议中content-length字段获取数据大小时，默认数据下载成功即迁移成功，不对数据做额外校验，且迁移时源端对象默认覆盖目的端同名对象。当源端对象能正常通过标准http协议中content-length字段获取数据大小时，则采用大小/最后修改时间校验方式来校验。
  --description
    optional    string    body    任务描述，不能超过255个字符，且不能包含^<>&"'等特殊字符。
  --dst_node.crypto_type
    optional    string    body    加解密类型，默认为DEFAULT，可选类型为DEFAULT、KMS
  --dst_node.kms_key_id
    optional    string    body    KMS密钥ID，36个字符
  --dst_node.save_prefix
    optional    string    body    目的端桶内路径前缀（拼接在对象key前面,组成新的key,拼接后不能超过1024个字符）。
  --dst_node.security_token
    optional    string    body    目的端的临时Token（最大长度16384个字符）。
  --dst_storage_policy
    optional    string    body    目的端存储类型设置，当且仅当目的端为华为云OBS时需要，默认为标准存储
    STANDARD：华为云OBS标准存储
    IA：华为云OBS低频存储
    ARCHIVE：华为云OBS归档存储
    DEEP_ARCHIVE：华为云OBS深度归档存储
    SRC_STORAGE_MAPPING：保留源端存储类型，将源端存储类型映射为华为云OBS存储类型
  --enable_failed_object_recording
    optional    boolean    body    是否记录失败对象，默认开启。
    
    开启后，如果有迁移失败对象，会在目的端存储失败对象信息。
  --enable_metadata_migration
    optional    boolean    body    是否启用元数据迁移，默认否。不启用时，为保证迁移任务正常运行，仍将为您迁移ContentType元数据。
  --enable_requester_pays
    optional    boolean    body    是否开启请求者付款，在启用后，请求者支付请求和数据传输费用。
  --enable_restore
    optional    boolean    body    是否自动解冻归档数据，默认否。
    
    开启后，如果遇到归档类型数据，会自动解冻再进行迁移。
  --migrate_since
    optional    integer    body    以时间戳方式表示的迁移指定时间（单位：秒），表示仅迁移在指定时间之后修改的源端待迁移对象。默认不设置迁移指定时间。
  --object_overwrite_mode
    optional    string    body    迁移前同名对象覆盖方式，用于迁移前判断源端与目的端有同名对象时，覆盖目的端或跳过迁移。默认SIZE_LAST_MODIFIED_COMPARISON_OVERWRITE。
    NO_OVERWRITE：不覆盖。迁移前源端对象与目的端对象同名时，不做对比直接跳过迁移。
    SIZE_LAST_MODIFIED_COMPARISON_OVERWRITE：大小/最后修改时间对比覆盖。默认配置。迁移前源端对象与目的端对象同名时，通过对比源端和目的端对象大小和最后修改时间，判断是否覆盖目的端，需满足源端/目的端对象的加密状态一致。源端与目的端同名对象大小不相同，或目的端对象的最后修改时间晚于源端对象的最后修改时间(源端较新)，覆盖目的端。 
    CRC64_COMPARISON_OVERWRITE：CRC64对比覆盖。目前仅支持华为/阿里/腾讯。迁移前源端对象与目的端对象同名时，通过对比源端和目的端对象元数据中CRC64值是否相同，判断是否覆盖目的端，需满足源端/目的端对象的加密状态一致。如果源端与目的端对象元数据中不存在CRC64值，则系统会默认使用SIZE_LAST_MODIFIED_COMPARISON_OVERWRITE(大小/最后修改时间对比覆盖)来对比进行覆盖判断。
    FULL_OVERWRITE：全覆盖。迁移前源端对象与目的端对象同名时，不做对比覆盖目的端。
  --smn_config.language
    optional    string    body    当前用户所使用的管理控制台的语言。
    
    可以选择zh-cn或者en-us。
  --smn_config.message_template_name
    optional    string    body    如果设置此值，则表示用模板方式发送smn信息。
    模板示例:
    {
    	“Task_Status”: "",
        "Task_Name" : "",
        "Start_Time": "",
        "Total_Time_Used": "",
        "Transferred_Data": "",
        "Average_Speed": "",
        "Source_Bucket": "",
        "Destination_Bucket": "",
        "List_File_Bucket": "",
        "List_File_Key": "",
        "Success_object_list_path": "",
        "Skip_object_list_path": "",
        "Failed_object_list_path": ""
    }
  --smn_config.topic_urn
    optional    string    body    迁移任务所绑定的SMN消息主题的urn号。
  --smn_config.trigger_conditions.[N]
    optional    array<string>    body    SMN消息的触发条件，取决于迁移任务状态。
    
    迁移任务状态的取值范围为SUCCESS或者FAILURE。
    
    - FAILURE表示任务失败后发送SMN消息。
    - SUCCESS表示任务成功后发送SMN消息。
  --source_cdn.authentication_key
    optional    string    body    CDN鉴权密钥，如果CDN需要进行鉴权，则此选项为必选。
    
    无需授权：无需配置此项。
    Qiniu：无需配置此项。
    Aliyun：根据authentication_type指定的鉴权方式配置此项。
    KingsoftCloud：无需配置此项。
  --source_cdn.authentication_type
    optional    string    body    鉴权类型:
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
  --source_cdn.crypto_type
    optional    string    body    加解密类型，默认为DEFAULT，可选类型为DEFAULT、KMS
  --source_cdn.domain
    optional    string    body    从指定域名获取对象。
  --source_cdn.kms_key_id
    optional    string    body    KMS密钥ID，36个字符
  --source_cdn.protocol
    optional    string    body    协议类型，支持http和https协议。
  --src_node.ak
    optional    string    body    源端桶的AK（最大长度100个字符），task_type为非url_list时，本参数为必选。
  --src_node.app_id
    optional    string    body    腾讯云APPID，当源端为腾讯云时，需要填写此参数，您可以在腾讯云控制台账号信息页面获取。
  --src_node.bucket
    optional    string    body    源端桶的名称，task_type为非url_list时，本参数为必选。
  --src_node.cloud_type
    optional    string    body    源端云服务提供商，task_type为非url_list时，本参数为URLSource且必选。
    
    可选值有AWS、Azure、Aliyun、Tencent、HuaweiCloud、QingCloud、KingsoftCloud、Baidu、Qiniu、Google、URLSource或者UCloud。默认值为Aliyun。
  --src_node.connection_string
    optional    string    body    连接字符串，用于微软云Blob鉴权
  --src_node.crypto_type
    optional    string    body    加解密类型，默认为DEFAULT，可选类型为DEFAULT、KMS
  --src_node.json_auth_file
    optional    string    body    用于谷歌云Cloud Storage鉴权
  --src_node.kms_key_id
    optional    string    body    KMS密钥ID，36个字符
  --src_node.list_file.list_file_key
    optional    string    body    对象列表文件或URL列表文件对象名。
  --src_node.list_file.list_file_num
    optional    string    body    存放对象列表文件的数量
  --src_node.list_file.obs_bucket
    optional    string    body    存放对象列表文件的OBS桶名。
    
    请确保与目的端桶处于同一区域，否则将导致任务创建失败。
  --src_node.object_key.[N]
    optional    array<string>    body    任务类型为对象迁移任务时，表示待迁移对象名称（以“/”结尾的字符串代表待迁移的文件夹，非“/”结尾的字符串代表待迁移的文件。）；
    任务类型为前缀迁移任务时，表示待迁移前缀。
    整桶迁移时，此参数设置为[""]。
  --src_node.region
    optional    string    body    源端桶所处的区域，task_type为非url_list时，本参数为必选。
  --src_node.security_token
    optional    string    body    源端桶的临时Token（最大长度16384个字符）
  --src_node.sk
    optional    string    body    源端桶的SK（最大长度100个字符），task_type为非url_list时，本参数为必选。
  --task_priority
    optional    string    body    HIGH：高优先级
    MEDIUM：中优先级
    LOW：低优先级
  --task_type
    optional    string    body    任务类型，默认为object。
    
    list：对象列表迁移
    url_list：URL列表迁移
    object：文件/文件夹迁移，默认
    prefix：对象前缀迁移
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud OMS CreateTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OMS CreateTask --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "bandwidth_policy": [
      {
        "end": "23:59",
        "max_bandwidth": 5242880,
        "start": "00:00"
      }
    ],
    "consistency_check": "size_last_modified",
    "description": "这是一个迁移任务",
    "dst_node": {
      "ak": "9NV6VOXXX...",
      "bucket": "dst_bucket",
      "crypto_type": "DEFAULT",
      "kms_key_id": "0d0466b0-e727-4d9c-b35d-f84bb474a37f",
      "region": "cn-north-1",
      "save_prefix": "1000-files",
      "security_token": "HtqVaHv2cBxxxxxxx",
      "sk": "HTqVahv2cBXXXXXX..."
    },
    "dst_storage_policy": "STANDARD",
    "enable_failed_object_recording": true,
    "enable_metadata_migration": false,
    "enable_requester_pays": "true",
    "enable_restore": true,
    "migrate_since": 1586490079,
    "object_overwrite_mode": "SIZE_LAST_MODIFIED_COMPARISON_OVERWRITE",
    "smn_config": {
      "language": "en-us",
      "message_template_name": "string",
      "topic_urn": "urn:smn:region:4cf2090802d94440b4cdd72ef26857b2:OMS",
      "trigger_conditions": [
        {}
      ]
    },
    "source_cdn": {
      "authentication_key": "xxx",
      "authentication_type": "ALIYUN_OSS_A",
      "crypto_type": "DEFAULT",
      "domain": "xxx.xxx.xxx",
      "kms_key_id": "0d0466b0-e727-4d9c-b35d-f84bb474a37f",
      "protocol": "https"
    },
    "src_node": {
      "ak": "src_ak",
      "app_id": "apptest123",
      "bucket": "src_bucket",
      "cloud_type": "HuaweiCloud",
      "connection_string": "string",
      "crypto_type": "DEFAULT",
      "json_auth_file": "string",
      "kms_key_id": "0d0466b0-e727-4d9c-b35d-f84bb474a37f",
      "list_file": {
        "list_file_key": "object_list_file.txt",
        "list_file_num": 10,
        "obs_bucket": "obs_bucket"
      },
      "object_key": [
        {}
      ],
      "region": "cn-north-1",
      "security_token": "security_token",
      "sk": "src_sk"
    },
    "task_priority": "HIGH",
    "task_type": "object"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud OMS CreateTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    integer    任务ID。
  task_name
    string    任务名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": 200429548242937,
  "task_name": "task_name"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
