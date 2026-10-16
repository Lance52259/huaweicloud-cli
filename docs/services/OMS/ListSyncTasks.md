# ListSyncTasks

查询用户名下所有同步任务信息

- 云服务：OMS（OMS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/sync-tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    查询返回同步任务列表当前页面的数量，默认查询10条。
    最多返回100条迁移任务信息。
  --offset
    optional    integer    query    起始的任务序号，默认为0。
    取值大于等于0，取值为0时从第一条开始查询。
  --status
    optional    string    query    同步任务状态（无该参数时代表查询所有状态的任务）：
    SYNCHRONIZING：同步中
    STOPPED：已停止
```

## 请求示例

```bash
hcloud OMS ListSyncTasks --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tasks.[N].sync_task_id
    string    同步任务ID
  tasks.[N].src_cloud_type
    string    源端云服务提供商。
    
    可选值有AWS、Azure、Aliyun、Tencent、HuaweiCloud、QingCloud、KingsoftCloud、Baidu、Qiniu、UCloud。默认值为Aliyun。
  tasks.[N].src_region
    string    源端桶所处的区域
  tasks.[N].src_bucket
    string    源端桶
  tasks.[N].create_time
    integer    同步任务创建时间（Unix时间戳，毫秒）
  tasks.[N].last_start_time
    integer    最近启动同步任务时间（Unix时间戳，毫秒）
  tasks.[N].dst_bucket
    string    目的端桶。
  tasks.[N].dst_region
    string    目的端region
  tasks.[N].description
    string    任务描述，不能超过255个字符，且不能包含<>()"'&等特殊字符。
  tasks.[N].status
    string    同步任务状态
    SYNCHRONIZING：同步中
    STOPPED：已停止
  tasks.[N].enable_metadata_migration
    boolean    是否启用元数据迁移，默认否。不启用时，为保证迁移任务正常运行，仍将为您迁移ContentType元数据。
  tasks.[N].enable_restore
    boolean    是否自动解冻归档数据，默认否。 开启后，如果遇到归档类型数据，会自动解冻再进行迁移。
  tasks.[N].app_id
    string    腾讯云APPID，当源端为腾讯云时，会返回此参数。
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
    string    迁移后对象一致性校验方式，用于迁移后校验对象是否一致，所有校验方式需满足源端/目的端对象的加密状态一致，具体校验方式和校验结果可通过对象列表查看。默认size_last_modified。
    size_last_modified：默认配置。迁移后，通过对比源端和目的端对象大小和最后修改时间，判断对象迁移后数据是否完整。源端与目的端同名对象大小相同，且目的端对象的最后修改时间不早于源端对象的最后修改时间，则代表该对象迁移成功。
    crc64：目前仅支持华为/阿里/腾讯。迁移后，通过对比源端和目的端对象元数据中CRC64值是否相同，判断对象是否迁移完成。如果源端与目的端对象元数据中不存在CRC64值，则系统会默认使用大小/最后修改时间校验方式来校验。
    no_check：目前仅支持HTTP/HTTPS数据源。当源端对象无法通过标准http协议中content-length字段获取数据大小时，默认数据下载成功即迁移成功，不对数据做额外校验。当源端对象能正常通过标准http协议中content-length字段获取数据大小时，则采用大小/最后修改时间校验方式来校验。
  count
    integer    满足查询条件的同步任务总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "tasks": [
    {
      "app_id": null,
      "consistency_check": "size_last_modified",
      "create_time": 1700639560751,
      "description": "sync task test",
      "dst_bucket": "oms-sdk-test-dst",
      "dst_region": "cn-north-7",
      "dst_storage_policy": null,
      "enable_metadata_migration": false,
      "enable_restore": false,
      "last_start_time": 1700639560751,
      "object_overwrite_mode": "SIZE_LAST_MODIFIED_COMPARISON_OVERWRITE",
      "source_cdn": null,
      "src_bucket": "oms-sdk-test-src",
      "src_cloud_type": "HuaweiCloud",
      "src_region": "cn-north-7",
      "status": "SYNCHRONIZING",
      "sync_task_id": "d18befdd-eb82-41f3-8019-bbb593d74a3e"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
