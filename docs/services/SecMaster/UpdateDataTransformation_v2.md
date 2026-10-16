# UpdateDataTransformation

更新数据加工

- 云服务：SecMaster（SecMaster）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/data-transformations/{{data_transformation_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --data_transformation_id
    required    string    path    数据转换 ID
  --workspace_id
    required    string    path    工作空间ID
  --belong
    optional    string    body    归属
  --cu_quota_amount
    optional    number    body    cu总量
  --data_transformation_name
    optional    string    body    数据转换名称
  --description
    optional    string    body    数据转换描述
  --directory
    optional    string    body    directory 目录分组
  --environment
    optional    string    body    **参数解释**:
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
    optional    string    body    **参数解释**:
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
  --output_table_ids.[N]
    optional    array<string>    body    UUID
  --output_table_names.[N]
    optional    array<string>    body    表名称
  --script
    optional    string    body    Job Script 作业脚本
  --status
    optional    string    body    **参数解释**:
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
```

## 请求示例

1. 执行 `hcloud SecMaster UpdateDataTransformation/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster UpdateDataTransformation/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "belong": "value",
    "cu_quota_amount": 1,
    "data_transformation_name": "value",
    "description": "value",
    "directory": "value",
    "environment": "value",
    "job_mode": "value",
    "job_mode_setting": {
      "batch_frequency_interval": 1,
      "batch_frequency_unit": "value",
      "batch_overtime_interval": 1,
      "batch_overtime_strategy_interval": 1,
      "batch_overtime_strategy_unit": "value",
      "batch_overtime_unit": "value",
      "dss_id": 1,
      "field_not_null_policy": "value",
      "search_delay_interval": 1,
      "search_delay_unit": "value",
      "search_frequency_interval": 1,
      "search_frequency_unit": "value",
      "search_overtime_interval": 1,
      "search_overtime_unit": "value",
      "search_period_interval": 1,
      "search_period_unit": "value",
      "search_table_id": "value",
      "search_table_name": "value",
      "streaming_checkpoint_ttl_interval": 1,
      "streaming_checkpoint_ttl_unit": "value",
      "streaming_startup_mode": "value",
      "streaming_state_ttl_interval": 1,
      "streaming_state_ttl_unit": "value"
    },
    "output_table_id": "value",
    "output_table_ids": [
      {}
    ],
    "output_table_names": [
      {}
    ],
    "script": "value",
    "status": "value"
  },
  "path": {
    "data_transformation_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud SecMaster UpdateDataTransformation/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
  "create_by": "test_account",
  "create_time": 1726822643601,
  "delete_time": 0,
  "description": "test",
  "directory": "",
  "environment": "PROD",
  "job_mode": "STREAMING",
  "job_mode_setting": {
    "field_not_null_policy": "LOOSE",
    "streaming_checkpoint_ttl_interval": 10,
    "streaming_checkpoint_ttl_unit": "MINUTE",
    "streaming_startup_mode": "REFRESH_NEW",
    "streaming_state_ttl_interval": 10,
    "streaming_state_ttl_unit": "MINUTE"
  },
  "output_table_ids": [
    "2a750856-48b9-4628-b892-1281febc54f5"
  ],
  "output_table_names": [
    "s_sec_mudi_6"
  ],
  "process_error": "NONE",
  "process_status": "UPDATING",
  "script": "SELECT * FROM s_sec_test;",
  "status": "DISABLED",
  "update_by": "test_user",
  "update_time": 1768293934298
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
