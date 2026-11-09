# CreateDataTransformation

创建数据加工

- 云服务：SecMaster（SecMaster）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/data-transformations`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    工作空间ID
  --cu_quota_amount
    required    number    body    数量
  --data_transformation_name
    required    string    body    数据转换名称
  --description
    required    string    body    数据转换描述
  --environment
    required    string    body    **参数解释**:
    环境类型
    - PROD 生产环境
    - TEST 测试环境
    
    **约束限制**
    不涉及
    **取值范围**:
    - PROD
    - TEST
    
    **默认值**
    不涉及
  --job_mode
    required    string    body    **参数解释**:
    作业模式
    - STREAMING 流式处理
    - BATCH 批处理
    - SEARCH 检索
    
    **约束限制**
    不涉及
    **取值范围**:
    - STREAMING
    - BATCH
    - SEARCH
    
    **默认值**
    不涉及
  --output_table_ids.[N]
    required    array<string>    body    UUID
  --output_table_names.[N]
    required    array<string>    body    表名称
  --script
    required    string    body    Job Script 作业脚本
  --status
    required    string    body    **参数解释**:
    作业状态
    - ENABLED 启用
    - DISABLED 禁用
    
    **约束限制**
    不涉及
    **取值范围**:
    - ENABLED
    - DISABLED
    
    **默认值**
    不涉及
  --belong
    optional    string    body    归属
  --directory
    optional    string    body    directory 目录分组
  --input_table_id.[N]
    optional    array<string>    body    UUID
  --input_table_names.[N]
    optional    array<string>    body    表名称
  --job_mode_setting.batch_frequency_interval
    optional    integer    body    整型间隔时长
  --job_mode_setting.batch_frequency_unit
    optional    string    body    **参数解释**:
    时间单位
    - MINUTE 分钟
    - HOUR 小时
    - DAY 天
    - MONTH 月
    
    **约束限制**
    不涉及
    **取值范围**:
    - MINUTE
    - HOUR
    - DAY
    - MONTH
    
    **默认值**
    不涉及
  --job_mode_setting.batch_overtime_interval
    optional    integer    body    整型间隔时长
  --job_mode_setting.batch_overtime_strategy_interval
    optional    integer    body    整型间隔时长
  --job_mode_setting.batch_overtime_strategy_unit
    optional    string    body    **参数解释**:
    时间单位
    - MINUTE 分钟
    - HOUR 小时
    - DAY 天
    - MONTH 月
    
    **约束限制**
    不涉及
    **取值范围**:
    - MINUTE
    - HOUR
    - DAY
    - MONTH
    
    **默认值**
    不涉及
  --job_mode_setting.batch_overtime_unit
    optional    string    body    **参数解释**:
    时间单位
    - MINUTE 分钟
    - HOUR 小时
    - DAY 天
    - MONTH 月
    
    **约束限制**
    不涉及
    **取值范围**:
    - MINUTE
    - HOUR
    - DAY
    - MONTH
    
    **默认值**
    不涉及
  --job_mode_setting.dss_id
    optional    integer    body    长整型间隔时长
  --job_mode_setting.field_not_null_policy
    optional    string    body    参数解释:
    作业表非空字段处理策略
    
    LOOSE 宽松
    STRICT 严格
    约束限制
    不涉及
    取值范围:
    
    LOOSE
    STRICT
    默认值
    LOOSE
  --job_mode_setting.search_delay_interval
    optional    integer    body    整型间隔时长
  --job_mode_setting.search_delay_unit
    optional    string    body    **参数解释**:
    时间单位
    - MINUTE 分钟
    - HOUR 小时
    - DAY 天
    - MONTH 月
    
    **约束限制**
    不涉及
    **取值范围**:
    - MINUTE
    - HOUR
    - DAY
    - MONTH
    
    **默认值**
    不涉及
  --job_mode_setting.search_frequency_interval
    optional    integer    body    整型间隔时长
  --job_mode_setting.search_frequency_unit
    optional    string    body    **参数解释**:
    时间单位
    - MINUTE 分钟
    - HOUR 小时
    - DAY 天
    - MONTH 月
    
    **约束限制**
    不涉及
    **取值范围**:
    - MINUTE
    - HOUR
    - DAY
    - MONTH
    
    **默认值**
    不涉及
  --job_mode_setting.search_overtime_interval
    optional    integer    body    整型间隔时长
  --job_mode_setting.search_overtime_unit
    optional    string    body    **参数解释**:
    时间单位
    - MINUTE 分钟
    - HOUR 小时
    - DAY 天
    - MONTH 月
    
    **约束限制**
    不涉及
    **取值范围**:
    - MINUTE
    - HOUR
    - DAY
    - MONTH
    
    **默认值**
    不涉及
  --job_mode_setting.search_period_interval
    optional    integer    body    整型间隔时长
  --job_mode_setting.search_period_unit
    optional    string    body    **参数解释**:
    时间单位
    - MINUTE 分钟
    - HOUR 小时
    - DAY 天
    - MONTH 月
    
    **约束限制**
    不涉及
    **取值范围**:
    - MINUTE
    - HOUR
    - DAY
    - MONTH
    
    **默认值**
    不涉及
  --job_mode_setting.search_table_id
    optional    string    body    UUID
  --job_mode_setting.search_table_name
    optional    string    body    表名称
  --job_mode_setting.streaming_checkpoint_ttl_interval
    optional    integer    body    整型间隔时长
  --job_mode_setting.streaming_checkpoint_ttl_unit
    optional    string    body    **参数解释**:
    时间单位
    - MINUTE 分钟
    - HOUR 小时
    - DAY 天
    - MONTH 月
    
    **约束限制**
    不涉及
    **取值范围**:
    - MINUTE
    - HOUR
    - DAY
    - MONTH
    
    **默认值**
    不涉及
  --job_mode_setting.streaming_startup_mode
    optional    string    body    **参数解释**:
    作业启动模式
    - UPGRADE 升级启动
    - REFRESH_NEW 全新启动
    
    **约束限制**
    不涉及
    **取值范围**:
    - UPGRADE
    - REFRESH_NEW
    
    **默认值**
    不涉及
  --job_mode_setting.streaming_state_ttl_interval
    optional    integer    body    整型间隔时长
  --job_mode_setting.streaming_state_ttl_unit
    optional    string    body    **参数解释**:
    时间单位
    - MINUTE 分钟
    - HOUR 小时
    - DAY 天
    - MONTH 月
    
    **约束限制**
    不涉及
    **取值范围**:
    - MINUTE
    - HOUR
    - DAY
    - MONTH
    
    **默认值**
    不涉及
  --output_table_id
    optional    string    body    UUID
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SecMaster CreateDataTransformation/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster CreateDataTransformation/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "belong": "SYSTEM",
    "cu_quota_amount": 1,
    "data_transformation_name": "Data Transformation",
    "description": "Data transformation description",
    "directory": "主机告警规则目录分组",
    "environment": "PROD",
    "input_table_id": [
      {}
    ],
    "input_table_names": [
      {}
    ],
    "job_mode": "BATCH",
    "job_mode_setting": {
      "batch_frequency_interval": 0,
      "batch_frequency_unit": "MINUTE",
      "batch_overtime_interval": 0,
      "batch_overtime_strategy_interval": 0,
      "batch_overtime_strategy_unit": "MINUTE",
      "batch_overtime_unit": "MINUTE",
      "dss_id": 0,
      "field_not_null_policy": "LOOSE",
      "search_delay_interval": 0,
      "search_delay_unit": "MINUTE",
      "search_frequency_interval": 0,
      "search_frequency_unit": "MINUTE",
      "search_overtime_interval": 0,
      "search_overtime_unit": "MINUTE",
      "search_period_interval": 0,
      "search_period_unit": "MINUTE",
      "search_table_id": "00000000-0000-0000-0000-000000000000",
      "search_table_name": "tableName",
      "streaming_checkpoint_ttl_interval": 0,
      "streaming_checkpoint_ttl_unit": "MINUTE",
      "streaming_startup_mode": "UPGRADE",
      "streaming_state_ttl_interval": 0,
      "streaming_state_ttl_unit": "MINUTE"
    },
    "output_table_id": "00000000-0000-0000-0000-000000000000",
    "output_table_ids": [
      {}
    ],
    "output_table_names": [
      {}
    ],
    "script": "select status, count(*) as count from table group by status",
    "status": "ENABLED"
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SecMaster CreateDataTransformation/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data_transformation_id
    string    UUID
  data_transformation_name
    string    数据转换名称
  script
    string    Job Script 作业脚本
  status
    string    **参数解释**:
    作业状态
    - ENABLED 启用
    - DISABLED 禁用
    
    **约束限制**
    不涉及
    **取值范围**:
    - ENABLED
    - DISABLED
    
    **默认值**
    不涉及
  directory
    string    directory 目录分组
  description
    string    数据转换描述
  job_mode
    string    **参数解释**:
    作业模式
    - STREAMING 流式处理
    - BATCH 批处理
    - SEARCH 检索
    
    **约束限制**
    不涉及
    **取值范围**:
    - STREAMING
    - BATCH
    - SEARCH
    
    **默认值**
    不涉及
  job_mode_setting.batch_overtime_interval
    integer    整型间隔时长
  job_mode_setting.batch_overtime_unit
    string    **参数解释**:
    时间单位
    - MINUTE 分钟
    - HOUR 小时
    - DAY 天
    - MONTH 月
    
    **约束限制**
    不涉及
    **取值范围**:
    - MINUTE
    - HOUR
    - DAY
    - MONTH
    
    **默认值**
    不涉及
  job_mode_setting.batch_frequency_interval
    integer    整型间隔时长
  job_mode_setting.batch_frequency_unit
    string    **参数解释**:
    时间单位
    - MINUTE 分钟
    - HOUR 小时
    - DAY 天
    - MONTH 月
    
    **约束限制**
    不涉及
    **取值范围**:
    - MINUTE
    - HOUR
    - DAY
    - MONTH
    
    **默认值**
    不涉及
  job_mode_setting.streaming_state_ttl_interval
    integer    整型间隔时长
  job_mode_setting.streaming_state_ttl_unit
    string    **参数解释**:
    时间单位
    - MINUTE 分钟
    - HOUR 小时
    - DAY 天
    - MONTH 月
    
    **约束限制**
    不涉及
    **取值范围**:
    - MINUTE
    - HOUR
    - DAY
    - MONTH
    
    **默认值**
    不涉及
  job_mode_setting.streaming_checkpoint_ttl_interval
    integer    整型间隔时长
  job_mode_setting.streaming_checkpoint_ttl_unit
    string    **参数解释**:
    时间单位
    - MINUTE 分钟
    - HOUR 小时
    - DAY 天
    - MONTH 月
    
    **约束限制**
    不涉及
    **取值范围**:
    - MINUTE
    - HOUR
    - DAY
    - MONTH
    
    **默认值**
    不涉及
  job_mode_setting.streaming_startup_mode
    string    **参数解释**:
    作业启动模式
    - UPGRADE 升级启动
    - REFRESH_NEW 全新启动
    
    **约束限制**
    不涉及
    **取值范围**:
    - UPGRADE
    - REFRESH_NEW
    
    **默认值**
    不涉及
  job_mode_setting.batch_overtime_strategy_interval
    integer    整型间隔时长
  job_mode_setting.batch_overtime_strategy_unit
    string    **参数解释**:
    时间单位
    - MINUTE 分钟
    - HOUR 小时
    - DAY 天
    - MONTH 月
    
    **约束限制**
    不涉及
    **取值范围**:
    - MINUTE
    - HOUR
    - DAY
    - MONTH
    
    **默认值**
    不涉及
  job_mode_setting.search_delay_interval
    integer    整型间隔时长
  job_mode_setting.search_delay_unit
    string    **参数解释**:
    时间单位
    - MINUTE 分钟
    - HOUR 小时
    - DAY 天
    - MONTH 月
    
    **约束限制**
    不涉及
    **取值范围**:
    - MINUTE
    - HOUR
    - DAY
    - MONTH
    
    **默认值**
    不涉及
  job_mode_setting.search_frequency_interval
    integer    整型间隔时长
  job_mode_setting.search_frequency_unit
    string    **参数解释**:
    时间单位
    - MINUTE 分钟
    - HOUR 小时
    - DAY 天
    - MONTH 月
    
    **约束限制**
    不涉及
    **取值范围**:
    - MINUTE
    - HOUR
    - DAY
    - MONTH
    
    **默认值**
    不涉及
  job_mode_setting.search_overtime_interval
    integer    整型间隔时长
  job_mode_setting.search_overtime_unit
    string    **参数解释**:
    时间单位
    - MINUTE 分钟
    - HOUR 小时
    - DAY 天
    - MONTH 月
    
    **约束限制**
    不涉及
    **取值范围**:
    - MINUTE
    - HOUR
    - DAY
    - MONTH
    
    **默认值**
    不涉及
  job_mode_setting.search_period_interval
    integer    整型间隔时长
  job_mode_setting.search_period_unit
    string    **参数解释**:
    时间单位
    - MINUTE 分钟
    - HOUR 小时
    - DAY 天
    - MONTH 月
    
    **约束限制**
    不涉及
    **取值范围**:
    - MINUTE
    - HOUR
    - DAY
    - MONTH
    
    **默认值**
    不涉及
  job_mode_setting.search_table_id
    string    UUID
  job_mode_setting.search_table_name
    string    表名称
  job_mode_setting.field_not_null_policy
    string    参数解释:
    作业表非空字段处理策略
    
    LOOSE 宽松
    STRICT 严格
    约束限制
    不涉及
    取值范围:
    
    LOOSE
    STRICT
    默认值
    LOOSE
  process_status
    string    **参数解释**:
    作业处理状态
    - COMPLETED 已完成
    - CREATING 创建中
    - UPDATING 更新中
    - ENABLING 启用中
    - DISABLING 停用中
    - DELETING 删除中
    - CREATE_FAILED 创建失败
    - UPDATE_FAILED 更新失败
    - ENABLE_FAILED 启用失败
    - DISABLE_FAILED 停用失败
    - DELETE_FAILED 删除失败
    - RECOVERING 恢复中
    
    **约束限制**
    不涉及
    **取值范围**:
    - COMPLETED
    - CREATING
    - UPDATING
    - ENABLING
    - DISABLING
    - DELETING
    - CREATE_FAILED
    - UPDATE_FAILED
    - ENABLE_FAILED
    - DISABLE_FAILED
    - DELETE_FAILED
    - RECOVERING
    
    **默认值**
    不涉及
  process_error
    string    **参数解释**:
    数据加工处理错误
    - NONE 无
    
    **约束限制**
    不涉及
    **取值范围**:
    - NONE
    
    **默认值**
    不涉及
  environment
    string    **参数解释**:
    环境类型
    - PROD 生产环境
    - TEST 测试环境
    
    **约束限制**
    不涉及
    **取值范围**:
    - PROD
    - TEST
    
    **默认值**
    不涉及
  output_table_id
    string    UUID
  output_table_name
    string    表名称
  output_table_ids.[N]
    array<string>    UUID
  output_table_names.[N]
    array<string>    表名称
  create_by
    string    创建者
  create_time
    integer    毫秒时间戳
  update_by
    string    更新者
  update_time
    integer    毫秒时间戳
  delete_time
    integer    毫秒时间戳
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_by": "test_user",
  "create_time": 1768535283921,
  "data_transformation_id": "0b1a2c82-499a-4f4d-bb3e-d48b30c9f432",
  "data_transformation_name": "test_data",
  "delete_time": 0,
  "description": "test",
  "directory": "",
  "environment": "PROD",
  "job_mode": "BATCH",
  "job_mode_setting": {
    "batch_frequency_interval": 10,
    "batch_frequency_unit": "MINUTE",
    "batch_overtime_interval": 10,
    "batch_overtime_unit": "MINUTE",
    "streaming_checkpoint_ttl_interval": 5
  },
  "output_table_ids": [
    "fb5fa744-bf09-40a4-be82-8cebd8a2df1d"
  ],
  "output_table_names": [
    "i_sec_hss_vul"
  ],
  "process_status": "CREATING",
  "script": "select * from security_alert limit 1",
  "status": "ENABLED",
  "update_by": "test_user",
  "update_time": 1768535283921
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
