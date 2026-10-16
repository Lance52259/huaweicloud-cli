# ListAggregationLogicTables

通过中英文名称、创建者、审核人、状态、修改时间分页查找汇总表信息，中英文名称支持模糊查询。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/design/aggregation-logic-tables`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    工作空间ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
  --X-Project-Id
    optional    string    header    项目ID，获取方法请参见[项目ID和账号ID](projectid_accountid.xml)。
    
    多project场景采用AK/SK认证的接口请求，则该字段必选。
  --approver
    optional    string    query    按审核人查询。
  --auto_generate
    optional    boolean    query    是否自动生成
  --begin_time
    optional    string    query    时间过滤左边界，与end_time一起使用，只支持时间范围过滤，单边过滤无效。格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --biz_catalog_id
    optional    string    query    所属的业务分层的ID。
  --create_by
    optional    string    query    按创建者查询。
  --end_time
    optional    string    query    时间过滤右边界，与begin_time一起使用只支持时间范围过滤，单边过滤无效。格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --l3_id
    optional    string    query    业务对象l3的ID，ID字符串。
  --limit
    optional    integer    query    每页查询条数，即查询Y条数据。默认值50，取值范围[1,100]。
  --name
    optional    string    query    按名称或编码模糊查询。
  --offset
    optional    integer    query    查询起始坐标，即跳过X条数据，仅支持0或limit的整数倍，不满足则向下取整，默认值0。
  --owner
    optional    string    query    按负责人查询。
  --status
    optional    string    query    业务状态。
    枚举值：
      - DRAFT: 草稿
      - PUBLISH_DEVELOPING: 发布待审批
      - PUBLISHED: 已发布
      - OFFLINE_DEVELOPING: 下线待审批
      - OFFLINE: 已下线
      - REJECT: 已驳回
  --sync_key
    optional    array<string>    query    同步任务类型枚举。
    枚举值：
      - BUSINESS_ASSET: 同步业务资产
      - DATA_QUALITY: 创建质量作业
      - TECHNICAL_ASSET: 同步技术资产
      - META_DATA_LINK: 资产关联
      - PHYSICAL_TABLE: 创建表（生产环境）
      - DEV_PHYSICAL_TABLE: 创建表（开发环境）
      - DLF_TASK: 创建数据开发作业
      - MATERIALIZATION: 数值落库（码表）
      - PUBLISH_TO_DLM: 发布数据服务API
      - SUMMARY_STATUS: 整体状态
  --sync_status
    optional    string    query    同步状态枚举。
    枚举值：
      - RUNNING: 同步中
      - NO_NEED: 未同步
      - SUMMARY_SUCCESS: 整体成功
      - SUMMARY_FAILED: 整体失败
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ListAggregationLogicTables --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ListAggregationLogicTables --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "approver": "value",
    "auto_generate": true,
    "begin_time": "value",
    "biz_catalog_id": "value",
    "create_by": "value",
    "end_time": "value",
    "l3_id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "owner": "value",
    "status": "value",
    "sync_key": [
      "value1"
    ],
    "sync_status": "value"
  }
}
```

```bash
hcloud DataArtsStudio ListAggregationLogicTables --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.value.records.[N].id
    string    汇总表的唯一系统ID，更新时必填，创建时不须填写，ID字符串。
  data.value.records.[N].tb_name
    string    汇总表英文名称，对应实际的物理表名。
  data.value.records.[N].tb_logic_name
    string    汇总表的中文名，用于展示使用。
  data.value.records.[N].l1_id
    string    主题域分组ID，只读，创建和更新时无需填写，ID字符串。
  data.value.records.[N].l2_id
    string    主题域ID，只读，创建和更新时无需填写。
  data.value.records.[N].l3_id
    string    汇总表所属主题的ID，必填，ID字符串。
  data.value.records.[N].description
    string    汇总表描述信息。
  data.value.records.[N].owner
    string    汇总表的资产责任人。
  data.value.records.[N].secret_type
    string    密级类型。
    枚举值：
      - PUBLIC: 公开
      - SECRET: 秘密
      - CONFIDENTIAL: 机密
      - SUPER_SECRET: 绝密
  data.value.records.[N].apply_bg
    string    适用bg。
  data.value.records.[N].create_by
    string    汇总表的创建人，只读，创建和更新时无需填写。
  data.value.records.[N].queue_name
    string    dli数据连接执行sql所需的队列，数据连接类型为DLI时必须填写。
  data.value.records.[N].dw_id
    string    汇总表所在的数据连接ID，为32位十六进制数字。
  data.value.records.[N].db_name
    string    汇总表所在的数据库名。
  data.value.records.[N].tb_id
    string    汇总表创建的表ID，是服务内部ID，只读，创建和更新时无需填写
  data.value.records.[N].schema
    string    汇总表所在的Schema名，DWS类型必须填写。
  data.value.records.[N].dw_name
    string    数据连接名称，只读，创建和更新时无需填写。
  data.value.records.[N].status
    string    实体的发布状态，只读，创建和更新时无需填写。
    枚举值：
      - DRAFT: 草稿
      - PUBLISH_DEVELOPING: 发布待审核
      - PUBLISHED: 已发布
      - OFFLINE_DEVELOPING: 下线待审核
      - OFFLINE: 已下线
      - REJECT: 已驳回
  data.value.records.[N].tb_guid
    string    表发布后，创建的数据目录技术资产guid，只读，创建和更新时无需填写。
  data.value.records.[N].tb_logic_guid
    string    表发布后，创建的数据目录业务资产guid，只读，创建和更新时无需填写。
  data.value.records.[N].dw_type
    string    数据连接类型，对应表所在的数仓类型，取值可以为DLI、DWS、MRS_HIVE、POSTGRESQL、MRS_SPARK、CLICKHOUSE、MYSQL、ORACLE和DORIS等。
  data.value.records.[N].l1
    string    主题域分组中文名，只读，创建和更新时无需填写。
  data.value.records.[N].l2
    string    主题域中文名，只读，创建和更新时无需填写。
  data.value.records.[N].l3
    string    业务对象中文名，只读，创建和更新时无需填写。
  data.value.records.[N].create_time
    string    创建时间，只读，创建和更新时无需填写。
  data.value.records.[N].update_time
    string    更新时间，只读，创建和更新时无需填写。
  data.value.records.[N].approval_info.id
    string    审批单ID，ID字符串。
  data.value.records.[N].approval_info.tenant_id
    string    项目ID，获取方式参考接口路径参数“project_id”。
  data.value.records.[N].approval_info.name_ch
    string    业务中文名。
  data.value.records.[N].approval_info.name_en
    string    业务英文名。
  data.value.records.[N].approval_info.biz_id
    string    业务ID，ID字符串。
  data.value.records.[N].approval_info.biz_type
    string    业务实体类型。
    枚举值：
     - AGGREGATION_LOGIC_TABLE: 汇总表
     - ATOMIC_INDEX: 原子指标
     - ATOMIC_METRIC: 原子指标（新）
     - BIZ_CATALOG: 流程架构目录
     - BIZ_METRIC: 业务指标
     - CODE_TABLE: 码表
     - COMMON_CONDITION: 通用限定
     - COMPOSITE_METRIC: 复合指标（新）
     - COMPOUND_METRIC: 复合指标
     - CONDITION_GROUP: 限定分组
     - DEGENERATE_DIMENSION: 退化维度
     - DERIVATIVE_INDEX: 衍生指标
     - DERIVED_METRIC: 衍生指标（新）
     - DIMENSION: 维度
     - DIMENSION_ATTRIBUTE: 维度属性
     - DIMENSION_HIERARCHIES: 维度层级
     - DIMENSION_LOGIC_TABLE: 维度表
     - DIMENSION_TABLE_ATTRIBUTE: 维度属性
     - DIRECTORY: 目录
     - FACT_ATTRIBUTE: 事实表属性
     - FACT_DIMENSION: 事实表维度
     - FACT_LOGIC_TABLE: 事实表
     - FACT_MEASURE: 事实表度量
     - FUNCTION: 函数
     - INFO_ARCH: 信息架构（批量修改主题使用）
     - MODEL: 模型
     - QUALITY_RULE: 质量规则
     - SECRECY_LEVEL: 密级
     - STANDARD_ELEMENT: 数据标准
     - STANDARD_ELEMENT_TEMPLATE: 数据标准模板
     - SUBJECT: 主题
     - SUMMARY_DIMENSION_ATTRIBUTE: 汇总表维度属性
     - SUMMARY_INDEX: 汇总表指标属性
     - SUMMARY_TIME: 汇总表时间周期属性
     - TABLE_MODEL: 关系模型（逻辑模型/物理模型）
     - TABLE_MODEL_ATTRIBUTE: 关系模型属性（逻辑模型/物理模型）
     - TABLE_MODEL_LOGIC: 逻辑实体
     - TABLE_TYPE: 表类型
     - TAG: 标签
     - TIME_CONDITION: 时间限定
  data.value.records.[N].approval_info.biz_info
    string    序列化之后的业务详情，类型是string。
  data.value.records.[N].approval_info.biz_info_obj
    object    业务详情，类型是object。
  data.value.records.[N].approval_info.biz_version
    integer    业务版本。
  data.value.records.[N].approval_info.biz_status
    string    实体的发布状态，只读，创建和更新时无需填写。
    枚举值：
      - DRAFT: 草稿
      - PUBLISH_DEVELOPING: 发布待审核
      - PUBLISHED: 已发布
      - OFFLINE_DEVELOPING: 下线待审核
      - OFFLINE: 已下线
      - REJECT: 已驳回
  data.value.records.[N].approval_info.approval_status
    string    业务审批状态，只读。
    枚举值：
      - DEVELOPING: 审核中
      - APPROVED: 审核通过
      - REJECT: 审核驳回
      - WITHDREW: 审核撤销
  data.value.records.[N].approval_info.approval_type
    string    业务审核类型。
    枚举值：
      - PUBLISH: 发布
      - OFFLINE: 下线
  data.value.records.[N].approval_info.submit_time
    string    提交时间。
  data.value.records.[N].approval_info.create_by
    string    创建者。
  data.value.records.[N].approval_info.l1
    string    主题域分组中文名，只读，创建和更新时无需填写。
  data.value.records.[N].approval_info.l2
    string    主题域中文名，只读，创建和更新时无需填写。
  data.value.records.[N].approval_info.l3
    string    业务对象中文名，只读，创建和更新时无需填写。
  data.value.records.[N].approval_info.approval_time
    string    审核时间。
  data.value.records.[N].approval_info.approver
    string    审核人。
  data.value.records.[N].approval_info.email
    string    审核人邮箱。
  data.value.records.[N].approval_info.msg
    string    审核信息。
  data.value.records.[N].approval_info.directory_path
    string    目录树。
  data.value.records.[N].new_biz.id
    string    ID信息，ID字符串。
  data.value.records.[N].new_biz.biz_type
    string    业务实体类型。
    枚举值：
     - AGGREGATION_LOGIC_TABLE: 汇总表
     - ATOMIC_INDEX: 原子指标
     - ATOMIC_METRIC: 原子指标（新）
     - BIZ_CATALOG: 流程架构目录
     - BIZ_METRIC: 业务指标
     - CODE_TABLE: 码表
     - COMMON_CONDITION: 通用限定
     - COMPOSITE_METRIC: 复合指标（新）
     - COMPOUND_METRIC: 复合指标
     - CONDITION_GROUP: 限定分组
     - DEGENERATE_DIMENSION: 退化维度
     - DERIVATIVE_INDEX: 衍生指标
     - DERIVED_METRIC: 衍生指标（新）
     - DIMENSION: 维度
     - DIMENSION_ATTRIBUTE: 维度属性
     - DIMENSION_HIERARCHIES: 维度层级
     - DIMENSION_LOGIC_TABLE: 维度表
     - DIMENSION_TABLE_ATTRIBUTE: 维度属性
     - DIRECTORY: 目录
     - FACT_ATTRIBUTE: 事实表属性
     - FACT_DIMENSION: 事实表维度
     - FACT_LOGIC_TABLE: 事实表
     - FACT_MEASURE: 事实表度量
     - FUNCTION: 函数
     - INFO_ARCH: 信息架构（批量修改主题使用）
     - MODEL: 模型
     - QUALITY_RULE: 质量规则
     - SECRECY_LEVEL: 密级
     - STANDARD_ELEMENT: 数据标准
     - STANDARD_ELEMENT_TEMPLATE: 数据标准模板
     - SUBJECT: 主题
     - SUMMARY_DIMENSION_ATTRIBUTE: 汇总表维度属性
     - SUMMARY_INDEX: 汇总表指标属性
     - SUMMARY_TIME: 汇总表时间周期属性
     - TABLE_MODEL: 关系模型（逻辑模型/物理模型）
     - TABLE_MODEL_ATTRIBUTE: 关系模型属性（逻辑模型/物理模型）
     - TABLE_MODEL_LOGIC: 逻辑实体
     - TABLE_TYPE: 表类型
     - TAG: 标签
     - TIME_CONDITION: 时间限定
  data.value.records.[N].new_biz.biz_id
    string    业务ID，ID字符串。
  data.value.records.[N].new_biz.biz_info
    string    业务对象信息。
  data.value.records.[N].new_biz.status
    string    实体的发布状态，只读，创建和更新时无需填写。
    枚举值：
      - DRAFT: 草稿
      - PUBLISH_DEVELOPING: 发布待审核
      - PUBLISHED: 已发布
      - OFFLINE_DEVELOPING: 下线待审核
      - OFFLINE: 已下线
      - REJECT: 已驳回
  data.value.records.[N].new_biz.biz_version
    integer    业务版本，只读。
  data.value.records.[N].new_biz.create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.records.[N].new_biz.update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.records.[N].dimension_group
    string    颗粒度ID。
  data.value.records.[N].group_name
    string    颗粒度名称，只读。
  data.value.records.[N].group_code
    string    颗粒度编码，只读。
  data.value.records.[N].time_period.id
    string    编码，ID字符串。
  data.value.records.[N].time_period.aggregation_logic_table_id
    string    所属汇总表ID，ID字符串。
  data.value.records.[N].time_period.ordinal
    integer    序号。
  data.value.records.[N].time_period.name_en
    string    字段名。
  data.value.records.[N].time_period.name_ch
    string    业务属性。
  data.value.records.[N].time_period.attribute_type
    string    业务实体类型。
    枚举值：
     - AGGREGATION_LOGIC_TABLE: 汇总表
     - ATOMIC_INDEX: 原子指标
     - ATOMIC_METRIC: 原子指标（新）
     - BIZ_CATALOG: 流程架构目录
     - BIZ_METRIC: 业务指标
     - CODE_TABLE: 码表
     - COMMON_CONDITION: 通用限定
     - COMPOSITE_METRIC: 复合指标（新）
     - COMPOUND_METRIC: 复合指标
     - CONDITION_GROUP: 限定分组
     - DEGENERATE_DIMENSION: 退化维度
     - DERIVATIVE_INDEX: 衍生指标
     - DERIVED_METRIC: 衍生指标（新）
     - DIMENSION: 维度
     - DIMENSION_ATTRIBUTE: 维度属性
     - DIMENSION_HIERARCHIES: 维度层级
     - DIMENSION_LOGIC_TABLE: 维度表
     - DIMENSION_TABLE_ATTRIBUTE: 维度属性
     - DIRECTORY: 目录
     - FACT_ATTRIBUTE: 事实表属性
     - FACT_DIMENSION: 事实表维度
     - FACT_LOGIC_TABLE: 事实表
     - FACT_MEASURE: 事实表度量
     - FUNCTION: 函数
     - INFO_ARCH: 信息架构（批量修改主题使用）
     - MODEL: 模型
     - QUALITY_RULE: 质量规则
     - SECRECY_LEVEL: 密级
     - STANDARD_ELEMENT: 数据标准
     - STANDARD_ELEMENT_TEMPLATE: 数据标准模板
     - SUBJECT: 主题
     - SUMMARY_DIMENSION_ATTRIBUTE: 汇总表维度属性
     - SUMMARY_INDEX: 汇总表指标属性
     - SUMMARY_TIME: 汇总表时间周期属性
     - TABLE_MODEL: 关系模型（逻辑模型/物理模型）
     - TABLE_MODEL_ATTRIBUTE: 关系模型属性（逻辑模型/物理模型）
     - TABLE_MODEL_LOGIC: 逻辑实体
     - TABLE_TYPE: 表类型
     - TAG: 标签
     - TIME_CONDITION: 时间限定
  data.value.records.[N].time_period.is_primary_key
    boolean    是否主键。
  data.value.records.[N].time_period.is_partition_key
    boolean    是否分区键。
  data.value.records.[N].time_period.secrecy_levels.[N].id
    string    密级ID，ID字符串。
  data.value.records.[N].time_period.secrecy_levels.[N].uuid
    string    数据安全主键。
  data.value.records.[N].time_period.secrecy_levels.[N].name
    string    密级名。
  data.value.records.[N].time_period.secrecy_levels.[N].slevel
    integer    密级等级。
  data.value.records.[N].time_period.secrecy_levels.[N].description
    string    密级描述。
  data.value.records.[N].time_period.secrecy_levels.[N].create_by
    string    创建人。
  data.value.records.[N].time_period.secrecy_levels.[N].update_by
    string    更新人。
  data.value.records.[N].time_period.secrecy_levels.[N].create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.records.[N].time_period.secrecy_levels.[N].update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.records.[N].time_period.secrecy_levels.[N].new_biz.id
    string    ID信息，ID字符串。
  data.value.records.[N].time_period.secrecy_levels.[N].new_biz.biz_type
    string    业务实体类型。
    枚举值：
     - AGGREGATION_LOGIC_TABLE: 汇总表
     - ATOMIC_INDEX: 原子指标
     - ATOMIC_METRIC: 原子指标（新）
     - BIZ_CATALOG: 流程架构目录
     - BIZ_METRIC: 业务指标
     - CODE_TABLE: 码表
     - COMMON_CONDITION: 通用限定
     - COMPOSITE_METRIC: 复合指标（新）
     - COMPOUND_METRIC: 复合指标
     - CONDITION_GROUP: 限定分组
     - DEGENERATE_DIMENSION: 退化维度
     - DERIVATIVE_INDEX: 衍生指标
     - DERIVED_METRIC: 衍生指标（新）
     - DIMENSION: 维度
     - DIMENSION_ATTRIBUTE: 维度属性
     - DIMENSION_HIERARCHIES: 维度层级
     - DIMENSION_LOGIC_TABLE: 维度表
     - DIMENSION_TABLE_ATTRIBUTE: 维度属性
     - DIRECTORY: 目录
     - FACT_ATTRIBUTE: 事实表属性
     - FACT_DIMENSION: 事实表维度
     - FACT_LOGIC_TABLE: 事实表
     - FACT_MEASURE: 事实表度量
     - FUNCTION: 函数
     - INFO_ARCH: 信息架构（批量修改主题使用）
     - MODEL: 模型
     - QUALITY_RULE: 质量规则
     - SECRECY_LEVEL: 密级
     - STANDARD_ELEMENT: 数据标准
     - STANDARD_ELEMENT_TEMPLATE: 数据标准模板
     - SUBJECT: 主题
     - SUMMARY_DIMENSION_ATTRIBUTE: 汇总表维度属性
     - SUMMARY_INDEX: 汇总表指标属性
     - SUMMARY_TIME: 汇总表时间周期属性
     - TABLE_MODEL: 关系模型（逻辑模型/物理模型）
     - TABLE_MODEL_ATTRIBUTE: 关系模型属性（逻辑模型/物理模型）
     - TABLE_MODEL_LOGIC: 逻辑实体
     - TABLE_TYPE: 表类型
     - TAG: 标签
     - TIME_CONDITION: 时间限定
  data.value.records.[N].time_period.secrecy_levels.[N].new_biz.biz_id
    string    业务ID，ID字符串。
  data.value.records.[N].time_period.secrecy_levels.[N].new_biz.biz_info
    string    业务对象信息。
  data.value.records.[N].time_period.secrecy_levels.[N].new_biz.status
    string    实体的发布状态，只读，创建和更新时无需填写。
    枚举值：
      - DRAFT: 草稿
      - PUBLISH_DEVELOPING: 发布待审核
      - PUBLISHED: 已发布
      - OFFLINE_DEVELOPING: 下线待审核
      - OFFLINE: 已下线
      - REJECT: 已驳回
  data.value.records.[N].time_period.secrecy_levels.[N].new_biz.biz_version
    integer    业务版本，只读。
  data.value.records.[N].time_period.secrecy_levels.[N].new_biz.create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.records.[N].time_period.secrecy_levels.[N].new_biz.update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.records.[N].time_period.not_null
    boolean    是否不为空。
  data.value.records.[N].time_period.description
    string    描述。
  data.value.records.[N].time_period.data_type
    string    字段类型。
  data.value.records.[N].time_period.domain_type
    string    字段类型所属域。
    枚举值：
      - NUMBER: 数字类型
      - STRING: 字符类型
      - DATETIME: 日期类型
      - BLOB: 大对象(BLOB)
      - OTHER: 其它类型
  data.value.records.[N].time_period.data_type_extend
    string    数据类型扩展字段。
  data.value.records.[N].time_period.ref_id
    string    属性关联对象的id
  data.value.records.[N].time_period.ref_name_ch
    string    属性关联对象的中文名
  data.value.records.[N].time_period.ref_name_en
    string    属性关联对象的英文名
  data.value.records.[N].time_period.stand_row_id
    string    关联的数据标准的ID，ID字符串。
  data.value.records.[N].time_period.stand_row_name
    string    关联的数据标准名称，只读。
  data.value.records.[N].time_period.quality_infos.[N].id
    string    编码ID，ID字符串。
  data.value.records.[N].time_period.quality_infos.[N].table_id
    string    表ID，只读，ID字符串。
  data.value.records.[N].time_period.quality_infos.[N].attr_id
    string    属性ID，只读，ID字符串。
  data.value.records.[N].time_period.quality_infos.[N].biz_type
    string    业务实体类型。
    枚举值：
     - AGGREGATION_LOGIC_TABLE: 汇总表
     - ATOMIC_INDEX: 原子指标
     - ATOMIC_METRIC: 原子指标（新）
     - BIZ_CATALOG: 流程架构目录
     - BIZ_METRIC: 业务指标
     - CODE_TABLE: 码表
     - COMMON_CONDITION: 通用限定
     - COMPOSITE_METRIC: 复合指标（新）
     - COMPOUND_METRIC: 复合指标
     - CONDITION_GROUP: 限定分组
     - DEGENERATE_DIMENSION: 退化维度
     - DERIVATIVE_INDEX: 衍生指标
     - DERIVED_METRIC: 衍生指标（新）
     - DIMENSION: 维度
     - DIMENSION_ATTRIBUTE: 维度属性
     - DIMENSION_HIERARCHIES: 维度层级
     - DIMENSION_LOGIC_TABLE: 维度表
     - DIMENSION_TABLE_ATTRIBUTE: 维度属性
     - DIRECTORY: 目录
     - FACT_ATTRIBUTE: 事实表属性
     - FACT_DIMENSION: 事实表维度
     - FACT_LOGIC_TABLE: 事实表
     - FACT_MEASURE: 事实表度量
     - FUNCTION: 函数
     - INFO_ARCH: 信息架构（批量修改主题使用）
     - MODEL: 模型
     - QUALITY_RULE: 质量规则
     - SECRECY_LEVEL: 密级
     - STANDARD_ELEMENT: 数据标准
     - STANDARD_ELEMENT_TEMPLATE: 数据标准模板
     - SUBJECT: 主题
     - SUMMARY_DIMENSION_ATTRIBUTE: 汇总表维度属性
     - SUMMARY_INDEX: 汇总表指标属性
     - SUMMARY_TIME: 汇总表时间周期属性
     - TABLE_MODEL: 关系模型（逻辑模型/物理模型）
     - TABLE_MODEL_ATTRIBUTE: 关系模型属性（逻辑模型/物理模型）
     - TABLE_MODEL_LOGIC: 逻辑实体
     - TABLE_TYPE: 表类型
     - TAG: 标签
     - TIME_CONDITION: 时间限定
  data.value.records.[N].time_period.quality_infos.[N].data_quality_id
    string    质量ID，ID字符串。
  data.value.records.[N].time_period.quality_infos.[N].show_control
    integer    是否要显示正则表达式。
  data.value.records.[N].time_period.quality_infos.[N].data_quality_name
    string    质量名称。
  data.value.records.[N].time_period.quality_infos.[N].alert_conf
    string    告警配置。
  data.value.records.[N].time_period.quality_infos.[N].expression
    string    正则相关校验规则中正则配置。
  data.value.records.[N].time_period.quality_infos.[N].extend_info
    string    扩展信息。
  data.value.records.[N].time_period.quality_infos.[N].from_standard
    boolean    是否来源于数据标准质量配置，只读。
  data.value.records.[N].time_period.quality_infos.[N].result_description
    string    结果说明。
  data.value.records.[N].time_period.quality_infos.[N].create_by
    string    创建人，只读。
  data.value.records.[N].time_period.quality_infos.[N].update_by
    string    更新人，只读。
  data.value.records.[N].time_period.quality_infos.[N].create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.records.[N].time_period.quality_infos.[N].update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.records.[N].time_period.alias
    string    别名。
  data.value.records.[N].table_attributes.[N].id
    string    编码，ID字符串。
  data.value.records.[N].table_attributes.[N].aggregation_logic_table_id
    string    所属汇总表ID，ID字符串。
  data.value.records.[N].table_attributes.[N].ordinal
    integer    序号。
  data.value.records.[N].table_attributes.[N].name_en
    string    字段名。
  data.value.records.[N].table_attributes.[N].name_ch
    string    业务属性。
  data.value.records.[N].table_attributes.[N].attribute_type
    string    业务实体类型。
    枚举值：
     - AGGREGATION_LOGIC_TABLE: 汇总表
     - ATOMIC_INDEX: 原子指标
     - ATOMIC_METRIC: 原子指标（新）
     - BIZ_CATALOG: 流程架构目录
     - BIZ_METRIC: 业务指标
     - CODE_TABLE: 码表
     - COMMON_CONDITION: 通用限定
     - COMPOSITE_METRIC: 复合指标（新）
     - COMPOUND_METRIC: 复合指标
     - CONDITION_GROUP: 限定分组
     - DEGENERATE_DIMENSION: 退化维度
     - DERIVATIVE_INDEX: 衍生指标
     - DERIVED_METRIC: 衍生指标（新）
     - DIMENSION: 维度
     - DIMENSION_ATTRIBUTE: 维度属性
     - DIMENSION_HIERARCHIES: 维度层级
     - DIMENSION_LOGIC_TABLE: 维度表
     - DIMENSION_TABLE_ATTRIBUTE: 维度属性
     - DIRECTORY: 目录
     - FACT_ATTRIBUTE: 事实表属性
     - FACT_DIMENSION: 事实表维度
     - FACT_LOGIC_TABLE: 事实表
     - FACT_MEASURE: 事实表度量
     - FUNCTION: 函数
     - INFO_ARCH: 信息架构（批量修改主题使用）
     - MODEL: 模型
     - QUALITY_RULE: 质量规则
     - SECRECY_LEVEL: 密级
     - STANDARD_ELEMENT: 数据标准
     - STANDARD_ELEMENT_TEMPLATE: 数据标准模板
     - SUBJECT: 主题
     - SUMMARY_DIMENSION_ATTRIBUTE: 汇总表维度属性
     - SUMMARY_INDEX: 汇总表指标属性
     - SUMMARY_TIME: 汇总表时间周期属性
     - TABLE_MODEL: 关系模型（逻辑模型/物理模型）
     - TABLE_MODEL_ATTRIBUTE: 关系模型属性（逻辑模型/物理模型）
     - TABLE_MODEL_LOGIC: 逻辑实体
     - TABLE_TYPE: 表类型
     - TAG: 标签
     - TIME_CONDITION: 时间限定
  data.value.records.[N].table_attributes.[N].is_primary_key
    boolean    是否主键。
  data.value.records.[N].table_attributes.[N].is_partition_key
    boolean    是否分区键。
  data.value.records.[N].table_attributes.[N].secrecy_levels.[N].id
    string    密级ID，ID字符串。
  data.value.records.[N].table_attributes.[N].secrecy_levels.[N].uuid
    string    数据安全主键。
  data.value.records.[N].table_attributes.[N].secrecy_levels.[N].name
    string    密级名。
  data.value.records.[N].table_attributes.[N].secrecy_levels.[N].slevel
    integer    密级等级。
  data.value.records.[N].table_attributes.[N].secrecy_levels.[N].description
    string    密级描述。
  data.value.records.[N].table_attributes.[N].secrecy_levels.[N].create_by
    string    创建人。
  data.value.records.[N].table_attributes.[N].secrecy_levels.[N].update_by
    string    更新人。
  data.value.records.[N].table_attributes.[N].secrecy_levels.[N].create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.records.[N].table_attributes.[N].secrecy_levels.[N].update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.records.[N].table_attributes.[N].secrecy_levels.[N].new_biz.id
    string    ID信息，ID字符串。
  data.value.records.[N].table_attributes.[N].secrecy_levels.[N].new_biz.biz_type
    string    业务实体类型。
    枚举值：
     - AGGREGATION_LOGIC_TABLE: 汇总表
     - ATOMIC_INDEX: 原子指标
     - ATOMIC_METRIC: 原子指标（新）
     - BIZ_CATALOG: 流程架构目录
     - BIZ_METRIC: 业务指标
     - CODE_TABLE: 码表
     - COMMON_CONDITION: 通用限定
     - COMPOSITE_METRIC: 复合指标（新）
     - COMPOUND_METRIC: 复合指标
     - CONDITION_GROUP: 限定分组
     - DEGENERATE_DIMENSION: 退化维度
     - DERIVATIVE_INDEX: 衍生指标
     - DERIVED_METRIC: 衍生指标（新）
     - DIMENSION: 维度
     - DIMENSION_ATTRIBUTE: 维度属性
     - DIMENSION_HIERARCHIES: 维度层级
     - DIMENSION_LOGIC_TABLE: 维度表
     - DIMENSION_TABLE_ATTRIBUTE: 维度属性
     - DIRECTORY: 目录
     - FACT_ATTRIBUTE: 事实表属性
     - FACT_DIMENSION: 事实表维度
     - FACT_LOGIC_TABLE: 事实表
     - FACT_MEASURE: 事实表度量
     - FUNCTION: 函数
     - INFO_ARCH: 信息架构（批量修改主题使用）
     - MODEL: 模型
     - QUALITY_RULE: 质量规则
     - SECRECY_LEVEL: 密级
     - STANDARD_ELEMENT: 数据标准
     - STANDARD_ELEMENT_TEMPLATE: 数据标准模板
     - SUBJECT: 主题
     - SUMMARY_DIMENSION_ATTRIBUTE: 汇总表维度属性
     - SUMMARY_INDEX: 汇总表指标属性
     - SUMMARY_TIME: 汇总表时间周期属性
     - TABLE_MODEL: 关系模型（逻辑模型/物理模型）
     - TABLE_MODEL_ATTRIBUTE: 关系模型属性（逻辑模型/物理模型）
     - TABLE_MODEL_LOGIC: 逻辑实体
     - TABLE_TYPE: 表类型
     - TAG: 标签
     - TIME_CONDITION: 时间限定
  data.value.records.[N].table_attributes.[N].secrecy_levels.[N].new_biz.biz_id
    string    业务ID，ID字符串。
  data.value.records.[N].table_attributes.[N].secrecy_levels.[N].new_biz.biz_info
    string    业务对象信息。
  data.value.records.[N].table_attributes.[N].secrecy_levels.[N].new_biz.status
    string    实体的发布状态，只读，创建和更新时无需填写。
    枚举值：
      - DRAFT: 草稿
      - PUBLISH_DEVELOPING: 发布待审核
      - PUBLISHED: 已发布
      - OFFLINE_DEVELOPING: 下线待审核
      - OFFLINE: 已下线
      - REJECT: 已驳回
  data.value.records.[N].table_attributes.[N].secrecy_levels.[N].new_biz.biz_version
    integer    业务版本，只读。
  data.value.records.[N].table_attributes.[N].secrecy_levels.[N].new_biz.create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.records.[N].table_attributes.[N].secrecy_levels.[N].new_biz.update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.records.[N].table_attributes.[N].not_null
    boolean    是否不为空。
  data.value.records.[N].table_attributes.[N].description
    string    描述。
  data.value.records.[N].table_attributes.[N].data_type
    string    字段类型。
  data.value.records.[N].table_attributes.[N].domain_type
    string    字段类型所属域。
    枚举值：
      - NUMBER: 数字类型
      - STRING: 字符类型
      - DATETIME: 日期类型
      - BLOB: 大对象(BLOB)
      - OTHER: 其它类型
  data.value.records.[N].table_attributes.[N].data_type_extend
    string    数据类型扩展字段。
  data.value.records.[N].table_attributes.[N].ref_id
    string    属性关联对象的id
  data.value.records.[N].table_attributes.[N].ref_name_ch
    string    属性关联对象的中文名
  data.value.records.[N].table_attributes.[N].ref_name_en
    string    属性关联对象的英文名
  data.value.records.[N].table_attributes.[N].stand_row_id
    string    关联的数据标准的ID，ID字符串。
  data.value.records.[N].table_attributes.[N].stand_row_name
    string    关联的数据标准名称，只读。
  data.value.records.[N].table_attributes.[N].quality_infos.[N].id
    string    编码ID，ID字符串。
  data.value.records.[N].table_attributes.[N].quality_infos.[N].table_id
    string    表ID，只读，ID字符串。
  data.value.records.[N].table_attributes.[N].quality_infos.[N].attr_id
    string    属性ID，只读，ID字符串。
  data.value.records.[N].table_attributes.[N].quality_infos.[N].biz_type
    string    业务实体类型。
    枚举值：
     - AGGREGATION_LOGIC_TABLE: 汇总表
     - ATOMIC_INDEX: 原子指标
     - ATOMIC_METRIC: 原子指标（新）
     - BIZ_CATALOG: 流程架构目录
     - BIZ_METRIC: 业务指标
     - CODE_TABLE: 码表
     - COMMON_CONDITION: 通用限定
     - COMPOSITE_METRIC: 复合指标（新）
     - COMPOUND_METRIC: 复合指标
     - CONDITION_GROUP: 限定分组
     - DEGENERATE_DIMENSION: 退化维度
     - DERIVATIVE_INDEX: 衍生指标
     - DERIVED_METRIC: 衍生指标（新）
     - DIMENSION: 维度
     - DIMENSION_ATTRIBUTE: 维度属性
     - DIMENSION_HIERARCHIES: 维度层级
     - DIMENSION_LOGIC_TABLE: 维度表
     - DIMENSION_TABLE_ATTRIBUTE: 维度属性
     - DIRECTORY: 目录
     - FACT_ATTRIBUTE: 事实表属性
     - FACT_DIMENSION: 事实表维度
     - FACT_LOGIC_TABLE: 事实表
     - FACT_MEASURE: 事实表度量
     - FUNCTION: 函数
     - INFO_ARCH: 信息架构（批量修改主题使用）
     - MODEL: 模型
     - QUALITY_RULE: 质量规则
     - SECRECY_LEVEL: 密级
     - STANDARD_ELEMENT: 数据标准
     - STANDARD_ELEMENT_TEMPLATE: 数据标准模板
     - SUBJECT: 主题
     - SUMMARY_DIMENSION_ATTRIBUTE: 汇总表维度属性
     - SUMMARY_INDEX: 汇总表指标属性
     - SUMMARY_TIME: 汇总表时间周期属性
     - TABLE_MODEL: 关系模型（逻辑模型/物理模型）
     - TABLE_MODEL_ATTRIBUTE: 关系模型属性（逻辑模型/物理模型）
     - TABLE_MODEL_LOGIC: 逻辑实体
     - TABLE_TYPE: 表类型
     - TAG: 标签
     - TIME_CONDITION: 时间限定
  data.value.records.[N].table_attributes.[N].quality_infos.[N].data_quality_id
    string    质量ID，ID字符串。
  data.value.records.[N].table_attributes.[N].quality_infos.[N].show_control
    integer    是否要显示正则表达式。
  data.value.records.[N].table_attributes.[N].quality_infos.[N].data_quality_name
    string    质量名称。
  data.value.records.[N].table_attributes.[N].quality_infos.[N].alert_conf
    string    告警配置。
  data.value.records.[N].table_attributes.[N].quality_infos.[N].expression
    string    正则相关校验规则中正则配置。
  data.value.records.[N].table_attributes.[N].quality_infos.[N].extend_info
    string    扩展信息。
  data.value.records.[N].table_attributes.[N].quality_infos.[N].from_standard
    boolean    是否来源于数据标准质量配置，只读。
  data.value.records.[N].table_attributes.[N].quality_infos.[N].result_description
    string    结果说明。
  data.value.records.[N].table_attributes.[N].quality_infos.[N].create_by
    string    创建人，只读。
  data.value.records.[N].table_attributes.[N].quality_infos.[N].update_by
    string    更新人，只读。
  data.value.records.[N].table_attributes.[N].quality_infos.[N].create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.records.[N].table_attributes.[N].quality_infos.[N].update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.records.[N].table_attributes.[N].alias
    string    别名。
  data.value.records.[N].physical_table
    string    同步状态。
    枚举值：
      - NO_NEED: 未同步
      - CREATE_SUCCESS: 创建成功
      - CREATE_FAILED: 创建失败
      - UPDATE_SUCCESS: 更新成功
      - UPDATE_FAILED: 更新失败
      - SUMMARY_SUCCESS: 整体成功
      - SUMMARY_FAILED: 整体失败
      - RUNNING: 整体运行
      - OFFLINE: 已下线
  data.value.records.[N].dev_physical_table
    string    同步状态。
    枚举值：
      - NO_NEED: 未同步
      - CREATE_SUCCESS: 创建成功
      - CREATE_FAILED: 创建失败
      - UPDATE_SUCCESS: 更新成功
      - UPDATE_FAILED: 更新失败
      - SUMMARY_SUCCESS: 整体成功
      - SUMMARY_FAILED: 整体失败
      - RUNNING: 整体运行
      - OFFLINE: 已下线
  data.value.records.[N].technical_asset
    string    同步状态。
    枚举值：
      - NO_NEED: 未同步
      - CREATE_SUCCESS: 创建成功
      - CREATE_FAILED: 创建失败
      - UPDATE_SUCCESS: 更新成功
      - UPDATE_FAILED: 更新失败
      - SUMMARY_SUCCESS: 整体成功
      - SUMMARY_FAILED: 整体失败
      - RUNNING: 整体运行
      - OFFLINE: 已下线
  data.value.records.[N].business_asset
    string    同步状态。
    枚举值：
      - NO_NEED: 未同步
      - CREATE_SUCCESS: 创建成功
      - CREATE_FAILED: 创建失败
      - UPDATE_SUCCESS: 更新成功
      - UPDATE_FAILED: 更新失败
      - SUMMARY_SUCCESS: 整体成功
      - SUMMARY_FAILED: 整体失败
      - RUNNING: 整体运行
      - OFFLINE: 已下线
  data.value.records.[N].meta_data_link
    string    同步状态。
    枚举值：
      - NO_NEED: 未同步
      - CREATE_SUCCESS: 创建成功
      - CREATE_FAILED: 创建失败
      - UPDATE_SUCCESS: 更新成功
      - UPDATE_FAILED: 更新失败
      - SUMMARY_SUCCESS: 整体成功
      - SUMMARY_FAILED: 整体失败
      - RUNNING: 整体运行
      - OFFLINE: 已下线
  data.value.records.[N].data_quality
    string    同步状态。
    枚举值：
      - NO_NEED: 未同步
      - CREATE_SUCCESS: 创建成功
      - CREATE_FAILED: 创建失败
      - UPDATE_SUCCESS: 更新成功
      - UPDATE_FAILED: 更新失败
      - SUMMARY_SUCCESS: 整体成功
      - SUMMARY_FAILED: 整体失败
      - RUNNING: 整体运行
      - OFFLINE: 已下线
  data.value.records.[N].dlf_task
    string    同步状态。
    枚举值：
      - NO_NEED: 未同步
      - CREATE_SUCCESS: 创建成功
      - CREATE_FAILED: 创建失败
      - UPDATE_SUCCESS: 更新成功
      - UPDATE_FAILED: 更新失败
      - SUMMARY_SUCCESS: 整体成功
      - SUMMARY_FAILED: 整体失败
      - RUNNING: 整体运行
      - OFFLINE: 已下线
  data.value.records.[N].publish_to_dlm
    string    同步状态。
    枚举值：
      - NO_NEED: 未同步
      - CREATE_SUCCESS: 创建成功
      - CREATE_FAILED: 创建失败
      - UPDATE_SUCCESS: 更新成功
      - UPDATE_FAILED: 更新失败
      - SUMMARY_SUCCESS: 整体成功
      - SUMMARY_FAILED: 整体失败
      - RUNNING: 整体运行
      - OFFLINE: 已下线
  data.value.records.[N].summary_status
    string    同步状态。
    枚举值：
      - NO_NEED: 未同步
      - CREATE_SUCCESS: 创建成功
      - CREATE_FAILED: 创建失败
      - UPDATE_SUCCESS: 更新成功
      - UPDATE_FAILED: 更新失败
      - SUMMARY_SUCCESS: 整体成功
      - SUMMARY_FAILED: 整体失败
      - RUNNING: 整体运行
      - OFFLINE: 已下线
  data.value.records.[N].distribute
    string    DISTRIBUTE BY [HASH(column)|REPLICATION]。
    枚举值：
      - HASH: 对指定的列进行Hash，通过映射，把数据分布到指定DN
      - REPLICATION: 表的每一行存在所有数据节点（DN）中，即每个数据节点都有完整的表数据
  data.value.records.[N].distribute_column
    string    DISTRIBUTE BY HASH column.
  data.value.records.[N].compression
    string    DWS数据压缩等级，列压缩等级为no/low/middle/high，行压缩等级为no/yes。
    枚举值：
      - "NO": 不压缩
      - "YES": 压缩
      - "LOW": 低等级压缩
      - "MIDDLE": 中等级压缩
      - "HIGH": 高等级压缩
  data.value.records.[N].obs_location
    string    外表路径。
  data.value.records.[N].pre_combine_field
    string    版本字段。
  data.value.records.[N].table_type
    string    表类型。
  data.value.records.[N].dlf_task_id
    string    DLF作业ID。
  data.value.records.[N].quality_id
    string    质量ID，ID字符串。
  data.value.records.[N].reversed
    boolean    是否是逆向的，只读。
  data.value.records.[N].table_version
    integer    为2时，表示汇总表是汇总生成的，只读。
  data.value.records.[N].partition_conf
    string    分区表达式。
  data.value.records.[N].dirty_out_switch
    boolean    异常数据输出开关。
  data.value.records.[N].dirty_out_database
    string    异常数据输出库。
  data.value.records.[N].dirty_out_prefix
    string    异常表前缀。
  data.value.records.[N].dirty_out_suffix
    string    异常表后缀。
  data.value.records.[N].alias
    string    别名。
  data.value.records.[N].configs
    string    其他配置。
  data.value.records.[N].self_defined_fields.[N].fd_name_ch
    string    自定义项中文名。
  data.value.records.[N].self_defined_fields.[N].fd_name_en
    string    自定义项英文名。
  data.value.records.[N].self_defined_fields.[N].not_null
    boolean    是否必填。
  data.value.records.[N].self_defined_fields.[N].fd_value
    string    属性值。
  data.value.records.[N].api_id
    string    API ID。
  data.value.records.[N].sql
    string    汇总表绑定的SQL。
  data.value.records.[N].dev_version
    string    开发环境版本，ID字符串。
  data.value.records.[N].prod_version
    string    生产环境版本，ID字符串。
  data.value.records.[N].dev_version_name
    string    开发环境版本名称
  data.value.records.[N].prod_version_name
    string    生产环境版本名称
  data.value.records.[N].env_type
    string    开发生产环境类型。
    枚举值：
      - INVALID_TYPE: 无效环境
      - DEV_TYPE: 开发环境
      - PROD_TYPE: 生产环境
      - DEV_PROD_TYPE: 开发生产环境
  data.value.records.[N].model_id
    string    所属模型ID，ID字符串。
  data.value.records.[N].model.id
    string    编号，ID字符串。
  data.value.records.[N].model.name
    string    工作区名字。
  data.value.records.[N].model.description
    string    描述。
  data.value.records.[N].model.is_physical
    boolean    是否为物理表。
  data.value.records.[N].model.frequent
    boolean    是否为常用。
  data.value.records.[N].model.top
    boolean    分层治理。
  data.value.records.[N].model.level
    string    数据治理分层。
    枚举值：
      - SDI: 贴源数据层
      - DWI: 数据整合层
      - DWR: 数据报告层
      - DM:  数据集市层
  data.value.records.[N].model.dw_type
    string    数据连接类型，对应表所在的数仓类型，取值可以为DLI、DWS、MRS_HIVE、POSTGRESQL、MRS_SPARK、CLICKHOUSE、MYSQL、ORACLE和DORIS等。
  data.value.records.[N].model.create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.records.[N].model.update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.records.[N].model.create_by
    string    创建人。
  data.value.records.[N].model.update_by
    string    更新人。
  data.value.records.[N].model.type
    string    工作区类型枚举。
    枚举值：
      - THIRD_NF: 关系建模
      - DIMENSION: 维度建模
  data.value.records.[N].model.biz_catalog_ids
    string    关联的业务分层的ID列表 {"l1Ids":[],"l2Ids":[],"l3Ids":[]}。
  data.value.records.[N].model.databases.[N]
    array<string>    数据库名称数组。
  data.value.records.[N].model.table_model_prefix
    string    模型校验前缀，长度不超过100，数字字母下划线组成，字母开头
  data.value.total
    integer    符合搜索条件的记录总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
