# ListDimensionLogicTables

通过中英文名称、创建者、审核人、状态、修改时间分页查找维度表信息。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/design/dimension-logic-tables`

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
  --begin_time
    optional    string    query    时间过滤左边界，与end_time一起使用，只支持时间范围过滤，单边过滤无效。格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --biz_catalog_id
    optional    string    query    所属的业务分层的ID。
  --create_by
    optional    string    query    按创建者查询。
  --dimension_id
    optional    string    query    依据维度ID查维度属性，ID字符串。
  --dimension_type
    optional    string    query    维度类型。
    枚举值：
      - COMMON: 普通维度
      - LOOKUP: 码表维度
      - HIERARCHIES: 层级维度
  --end_time
    optional    string    query    时间过滤右边界，与begin_time一起使用只支持时间范围过滤，单边过滤无效。格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --l2_id
    optional    string    query    主题域l2的ID，ID字符串。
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

1. 执行 `hcloud DataArtsStudio ListDimensionLogicTables --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ListDimensionLogicTables --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "approver": "value",
    "begin_time": "value",
    "biz_catalog_id": "value",
    "create_by": "value",
    "dimension_id": "value",
    "dimension_type": "value",
    "end_time": "value",
    "l2_id": "value",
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
hcloud DataArtsStudio ListDimensionLogicTables --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.value.total
    integer    总量。
  data.value.records.[N].id
    string    表ID
  data.value.records.[N].tb_name
    string    表名称。
  data.value.records.[N].tb_logic_name
    string    逻辑实体名。
  data.value.records.[N].l1_id
    string    主题域分组ID，只读，ID字符串。
  data.value.records.[N].l2_id
    string    主题域ID，只读，创建和更新时无需填写。
  data.value.records.[N].l3_id
    string    业务对象ID，ID字符串。
  data.value.records.[N].create_by
    string    创建人。
  data.value.records.[N].description
    string    描述。
  data.value.records.[N].dimension_id
    string    所属维度ID，ID字符串。
  data.value.records.[N].owner
    string    资产责任人。
  data.value.records.[N].dimension_type
    string    维度类型。
    枚举值：
      - COMMON: 普通维度
      - LOOKUP: 码表维度
      - HIERARCHIES: 层级维度
  data.value.records.[N].code_table_id
    string    引用码表ID，ID字符串。
  data.value.records.[N].code_table.id
    string    码表ID，ID字符串。
  data.value.records.[N].code_table.name_en
    string    表名称，英文名。
  data.value.records.[N].code_table.name_ch
    string    表名称，中文名。
  data.value.records.[N].code_table.tb_version
    integer    表版本。
  data.value.records.[N].code_table.directory_id
    string    目录ID，ID字符串。
  data.value.records.[N].code_table.directory_path
    string    目录树。
  data.value.records.[N].code_table.description
    string    描述。
  data.value.records.[N].code_table.create_by
    string    创建人。
  data.value.records.[N].code_table.status
    string    实体的发布状态，只读，创建和更新时无需填写。
    枚举值：
      - DRAFT: 草稿
      - PUBLISH_DEVELOPING: 发布待审核
      - PUBLISHED: 已发布
      - OFFLINE_DEVELOPING: 下线待审核
      - OFFLINE: 已下线
      - REJECT: 已驳回
  data.value.records.[N].code_table.create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.records.[N].code_table.update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.records.[N].code_table.approval_info.id
    string    审批单ID，ID字符串。
  data.value.records.[N].code_table.approval_info.tenant_id
    string    项目ID，获取方式参考接口路径参数“project_id”。
  data.value.records.[N].code_table.approval_info.name_ch
    string    业务中文名。
  data.value.records.[N].code_table.approval_info.name_en
    string    业务英文名。
  data.value.records.[N].code_table.approval_info.biz_id
    string    业务ID，ID字符串。
  data.value.records.[N].code_table.approval_info.biz_type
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
  data.value.records.[N].code_table.approval_info.biz_info
    string    序列化之后的业务详情，类型是string。
  data.value.records.[N].code_table.approval_info.biz_info_obj
    object    业务详情，类型是object。
  data.value.records.[N].code_table.approval_info.biz_version
    integer    业务版本。
  data.value.records.[N].code_table.approval_info.biz_status
    string    实体的发布状态，只读，创建和更新时无需填写。
    枚举值：
      - DRAFT: 草稿
      - PUBLISH_DEVELOPING: 发布待审核
      - PUBLISHED: 已发布
      - OFFLINE_DEVELOPING: 下线待审核
      - OFFLINE: 已下线
      - REJECT: 已驳回
  data.value.records.[N].code_table.approval_info.approval_status
    string    业务审批状态，只读。
    枚举值：
      - DEVELOPING: 审核中
      - APPROVED: 审核通过
      - REJECT: 审核驳回
      - WITHDREW: 审核撤销
  data.value.records.[N].code_table.approval_info.approval_type
    string    业务审核类型。
    枚举值：
      - PUBLISH: 发布
      - OFFLINE: 下线
  data.value.records.[N].code_table.approval_info.submit_time
    string    提交时间。
  data.value.records.[N].code_table.approval_info.create_by
    string    创建者。
  data.value.records.[N].code_table.approval_info.l1
    string    主题域分组中文名，只读，创建和更新时无需填写。
  data.value.records.[N].code_table.approval_info.l2
    string    主题域中文名，只读，创建和更新时无需填写。
  data.value.records.[N].code_table.approval_info.l3
    string    业务对象中文名，只读，创建和更新时无需填写。
  data.value.records.[N].code_table.approval_info.approval_time
    string    审核时间。
  data.value.records.[N].code_table.approval_info.approver
    string    审核人。
  data.value.records.[N].code_table.approval_info.email
    string    审核人邮箱。
  data.value.records.[N].code_table.approval_info.msg
    string    审核信息。
  data.value.records.[N].code_table.approval_info.directory_path
    string    目录树。
  data.value.records.[N].code_table.new_biz.id
    string    ID信息，ID字符串。
  data.value.records.[N].code_table.new_biz.biz_type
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
  data.value.records.[N].code_table.new_biz.biz_id
    string    业务ID，ID字符串。
  data.value.records.[N].code_table.new_biz.biz_info
    string    业务对象信息。
  data.value.records.[N].code_table.new_biz.status
    string    实体的发布状态，只读，创建和更新时无需填写。
    枚举值：
      - DRAFT: 草稿
      - PUBLISH_DEVELOPING: 发布待审核
      - PUBLISHED: 已发布
      - OFFLINE_DEVELOPING: 下线待审核
      - OFFLINE: 已下线
      - REJECT: 已驳回
  data.value.records.[N].code_table.new_biz.biz_version
    integer    业务版本，只读。
  data.value.records.[N].code_table.new_biz.create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.records.[N].code_table.new_biz.update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.records.[N].code_table.code_table_fields.[N].id
    string    码表字段ID，ID字符串。
  data.value.records.[N].code_table.code_table_fields.[N].code_table_id
    string    所属码表ID，ID字符串。
  data.value.records.[N].code_table.code_table_fields.[N].ordinal
    integer    序号。
  data.value.records.[N].code_table.code_table_fields.[N].name_en
    string    字段名，英文。
  data.value.records.[N].code_table.code_table_fields.[N].name_ch
    string    字段名，中文。
  data.value.records.[N].code_table.code_table_fields.[N].description
    string    描述。
  data.value.records.[N].code_table.code_table_fields.[N].data_type
    string    字段类型。
  data.value.records.[N].code_table.code_table_fields.[N].domain_type
    string    字段类型所属域。
    枚举值：
      - NUMBER: 数字类型
      - STRING: 字符类型
      - DATETIME: 日期类型
      - BLOB: 大对象(BLOB)
      - OTHER: 其它类型
  data.value.records.[N].code_table.code_table_fields.[N].data_type_extend
    string    数据类型扩展字段。
  data.value.records.[N].code_table.code_table_fields.[N].is_unique_key
    boolean    是否唯一。
  data.value.records.[N].code_table.code_table_fields.[N].code_table_field_values.[N].id
    string    码表字段ID，ID字符串。
  data.value.records.[N].code_table.code_table_fields.[N].code_table_field_values.[N].fd_id
    string    所属码表属性ID，ID字符串。
  data.value.records.[N].code_table.code_table_fields.[N].code_table_field_values.[N].fd_value
    string    码表属性值。
  data.value.records.[N].code_table.code_table_fields.[N].code_table_field_values.[N].ordinal
    integer    序号。
  data.value.records.[N].code_table.code_table_fields.[N].code_table_field_values.[N].description
    string    描述。
  data.value.records.[N].code_table.code_table_fields.[N].count_field_values
    integer    码表属性值总数。
  data.value.records.[N].queue_name
    string    dli数据连接执行sql所需的队列，数据连接类型为DLI时必须。
  data.value.records.[N].dw_id
    string    数据连接ID。
  data.value.records.[N].reversed
    boolean    是否是逆向的。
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
  data.value.records.[N].db_name
    string    库名。
  data.value.records.[N].tb_id
    string    数据表ID，只读。
  data.value.records.[N].schema
    string    DWS类型需要。
  data.value.records.[N].table_type
    string    表类型。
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
  data.value.records.[N].dimension_name
    string    关联维度名称，只读。
  data.value.records.[N].attributes.[N].id
    string    维度表ID，ID字符串。
  data.value.records.[N].attributes.[N].dimension_logic_table_id
    string    所属维表ID。
  data.value.records.[N].attributes.[N].ordinal
    integer    序号
  data.value.records.[N].attributes.[N].dimension_attribute_id
    string    维度属性ID，ID字符串。
  data.value.records.[N].attributes.[N].name_en
    string    字段名，只读。
  data.value.records.[N].attributes.[N].name_ch
    string    业务属性，只读。
  data.value.records.[N].attributes.[N].description
    string    描述，只读。
  data.value.records.[N].attributes.[N].data_type
    string    字段类型。
  data.value.records.[N].attributes.[N].domain_type
    string    字段类型所属域。
    枚举值：
      - NUMBER: 数字类型
      - STRING: 字符类型
      - DATETIME: 日期类型
      - BLOB: 大对象(BLOB)
      - OTHER: 其它类型
  data.value.records.[N].attributes.[N].data_type_extend
    string    数据类型扩展字段。
  data.value.records.[N].attributes.[N].is_primary_key
    boolean    是否主键，只读。
  data.value.records.[N].attributes.[N].is_biz_primary
    boolean    是否业务主键。
  data.value.records.[N].attributes.[N].is_partition_key
    boolean    是否主键分区，只读。
  data.value.records.[N].attributes.[N].not_null
    boolean    是否不为空。
  data.value.records.[N].attributes.[N].stand_row_id
    string    关联的数据标准的ID，ID字符串。
  data.value.records.[N].attributes.[N].stand_row_name
    string    关联的数据标准名称，只读。
  data.value.records.[N].attributes.[N].quality_infos.[N].id
    string    编码ID，ID字符串。
  data.value.records.[N].attributes.[N].quality_infos.[N].table_id
    string    表ID，只读，ID字符串。
  data.value.records.[N].attributes.[N].quality_infos.[N].attr_id
    string    属性ID，只读，ID字符串。
  data.value.records.[N].attributes.[N].quality_infos.[N].biz_type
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
  data.value.records.[N].attributes.[N].quality_infos.[N].data_quality_id
    string    质量ID，ID字符串。
  data.value.records.[N].attributes.[N].quality_infos.[N].show_control
    integer    是否要显示正则表达式。
  data.value.records.[N].attributes.[N].quality_infos.[N].data_quality_name
    string    质量名称。
  data.value.records.[N].attributes.[N].quality_infos.[N].alert_conf
    string    告警配置。
  data.value.records.[N].attributes.[N].quality_infos.[N].expression
    string    正则相关校验规则中正则配置。
  data.value.records.[N].attributes.[N].quality_infos.[N].extend_info
    string    扩展信息。
  data.value.records.[N].attributes.[N].quality_infos.[N].from_standard
    boolean    是否来源于数据标准质量配置，只读。
  data.value.records.[N].attributes.[N].quality_infos.[N].result_description
    string    结果说明。
  data.value.records.[N].attributes.[N].quality_infos.[N].create_by
    string    创建人，只读。
  data.value.records.[N].attributes.[N].quality_infos.[N].update_by
    string    更新人，只读。
  data.value.records.[N].attributes.[N].quality_infos.[N].create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.records.[N].attributes.[N].quality_infos.[N].update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.records.[N].attributes.[N].alias
    string    别名。
  data.value.records.[N].attributes.[N].self_defined_fields.[N].fd_name_ch
    string    自定义项中文名。
  data.value.records.[N].attributes.[N].self_defined_fields.[N].fd_name_en
    string    自定义项英文名。
  data.value.records.[N].attributes.[N].self_defined_fields.[N].not_null
    boolean    是否必填。
  data.value.records.[N].attributes.[N].self_defined_fields.[N].fd_value
    string    属性值。
  data.value.records.[N].attributes.[N].secrecy_levels.[N].id
    string    密级ID，ID字符串。
  data.value.records.[N].attributes.[N].secrecy_levels.[N].uuid
    string    数据安全主键。
  data.value.records.[N].attributes.[N].secrecy_levels.[N].name
    string    密级名。
  data.value.records.[N].attributes.[N].secrecy_levels.[N].slevel
    integer    密级等级。
  data.value.records.[N].attributes.[N].secrecy_levels.[N].description
    string    密级描述。
  data.value.records.[N].attributes.[N].secrecy_levels.[N].create_by
    string    创建人。
  data.value.records.[N].attributes.[N].secrecy_levels.[N].update_by
    string    更新人。
  data.value.records.[N].attributes.[N].secrecy_levels.[N].create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.records.[N].attributes.[N].secrecy_levels.[N].update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.records.[N].attributes.[N].secrecy_levels.[N].new_biz.id
    string    ID信息，ID字符串。
  data.value.records.[N].attributes.[N].secrecy_levels.[N].new_biz.biz_type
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
  data.value.records.[N].attributes.[N].secrecy_levels.[N].new_biz.biz_id
    string    业务ID，ID字符串。
  data.value.records.[N].attributes.[N].secrecy_levels.[N].new_biz.biz_info
    string    业务对象信息。
  data.value.records.[N].attributes.[N].secrecy_levels.[N].new_biz.status
    string    实体的发布状态，只读，创建和更新时无需填写。
    枚举值：
      - DRAFT: 草稿
      - PUBLISH_DEVELOPING: 发布待审核
      - PUBLISHED: 已发布
      - OFFLINE_DEVELOPING: 下线待审核
      - OFFLINE: 已下线
      - REJECT: 已驳回
  data.value.records.[N].attributes.[N].secrecy_levels.[N].new_biz.biz_version
    integer    业务版本，只读。
  data.value.records.[N].attributes.[N].secrecy_levels.[N].new_biz.create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.records.[N].attributes.[N].secrecy_levels.[N].new_biz.update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.records.[N].dw_type
    string    数据连接类型，对应表所在的数仓类型，取值可以为DLI、DWS、MRS_HIVE、POSTGRESQL、MRS_SPARK、CLICKHOUSE、MYSQL、ORACLE和DORIS等。
  data.value.records.[N].dw_name
    string    数据连接名称，只读，创建和更新时无需填写。
  data.value.records.[N].l1
    string    主题域分组中文名，只读，创建和更新时无需填写。
  data.value.records.[N].l2
    string    主题域中文名，只读，创建和更新时无需填写。
  data.value.records.[N].l3
    string    业务对象中文名，只读，创建和更新时无需填写。
  data.value.records.[N].create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.records.[N].update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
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
  data.value.records.[N].materialization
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
  data.value.records.[N].quality_id
    string    质量ID，ID字符串。
  data.value.records.[N].alias
    string    别名。
  data.value.records.[N].self_defined_fields.[N].fd_name_ch
    string    自定义项中文名。
  data.value.records.[N].self_defined_fields.[N].fd_name_en
    string    自定义项英文名。
  data.value.records.[N].self_defined_fields.[N].not_null
    boolean    是否必填。
  data.value.records.[N].self_defined_fields.[N].fd_value
    string    属性值。
  data.value.records.[N].obs_location
    string    外表路径
  data.value.records.[N].configs
    string    其他配置
  data.value.records.[N].dev_version
    string    开发环境版本，ID字符串。
  data.value.records.[N].prod_version
    string    生产环境版本，ID字符串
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
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "value": {
      "records": [
        {
          "alias": "string",
          "approval_info": {
            "approval_status": "DEVELOPING",
            "approval_time": "2021-08-09T10:45:53+08:00",
            "approval_type": "PUBLISH",
            "approver": "user_abc",
            "biz_id": "767881541136298009",
            "biz_info": "{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1622188710000,\"l3Id\":\"767858832775983104\",\"l2Id\":\"767858832750817280\",\"alias\":null,\"extendInfo\":\"{\\\"columnTag\\\":\\\" \\\",\\\"tableTag\\\":\\\" \\\",\\\"dirtyOutDatabase\\\":\\\"\\\",\\\"dirtyOutPrefix\\\":\\\"\\\",\\\"dirtyOutSuffix\\\":\\\"\\\",\\\"dirtyOutSwitch\\\":\\\"false\\\"}\",\"id\":\"767881541136298009\",\"description\":\"bnvdxcf\",\"tenantId\":\"62099355b894428e8916573ae635f1f9-workspace-81925a12ee4641f695d2f8d0112b33a4\",\"tbName\":\"dwi_taxi_trip_data\",\"tbLogicName\":\"标准出行数据\",\"owner\":\"CLOUDBU_TIXA_DATA\",\"queueName\":\"default\",\"schema\":\"\",\"dbName\":\"autotest\",\"distribute\":null,\"distributeColumn\":null,\"dwId\":\"8a94804c753782fb017540fdd3d1001a\",\"dwName\":\"dli\",\"dwType\":\"DLI\",\"physicalTable\":\"CREATE_SUCCESS\",\"technicalAsset\":\"UPDATE_SUCCESS\",\"businessAsset\":\"UPDATE_SUCCESS\",\"metaDataLink\":\"UPDATE_SUCCESS\",\"dataQuality\":\"UPDATE_SUCCESS\",\"dlfTask\":\"NO_NEED\",\"summaryStatus\":\"SUMMARY_SUCCESS\",\"publishToDlm\":null,\"apiId\":null,\"tbLogicGuid\":\"5fb37308-40b7-413c-9ee9-8cc5836d5762\",\"tbGuid\":\"461539cc-9e0c-43e0-ae03-947f2b325d4a\",\"tbId\":\"NativeTable-8a94804c753782fb017540fdd3d1001a-autotest-dwi_taxi_trip_data\",\"partitionConf\":\"\",\"qualityOwner\":null,\"qualityId\":\"791335443617796097\",\"useRecentlyPartition\":false,\"reversed\":null,\"dirtyOutSwitch\":false,\"dirtyOutDatabase\":\"\",\"dirtyOutPrefix\":\"\",\"dirtyOutSuffix\":\"\",\"dlfTaskId\":null,\"selfDefinedFields\":null,\"scheduleTime\":null,\"modelId\":\"767857927888449536\",\"parentTableId\":null,\"parentTableName\":null,\"parentTableCode\":null,\"logicTbName\":\"标准出行数据\",\"logicTbGuid\":\"5fb37308-40b7-413c-9ee9-8cc5836d5762\",\"logicTbId\":null,\"bizCatalogId\":\"767858832775983104\",\"bizCatalogGuid\":null,\"catalogPath\":\"{\\\"l1Id\\\":\\\"767858832738234368\\\",\\\"l2Id\\\":\\\"767858832750817280\\\",\\\"l3Id\\\":\\\"767858832775983104\\\",\\\"l4Id\\\":\\\"\\\",\\\"l5Id\\\":\\\"\\\",\\\"l6Id\\\":\\\"\\\",\\\"l7Id\\\":\\\"\\\"}\",\"secretType\":\"PUBLIC\",\"tableType\":\"MANAGED\",\"dataFormat\":\"Parquet\",\"configs\":\"{}\",\"obsBucket\":null,\"obsLocation\":null,\"approval\":null,\"tags\":[],\"attributes\":[{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541136297993\",\"nameEn\":\"vendor_id\",\"nameCh\":\"供应商编号\",\"description\":null,\"obsLocation\":\"供应商编号\",\"dataType\":\"BIGINT\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":1,\"tableModelId\":null,\"standRowId\":\"767881011295039488\",\"standRowName\":\"供应商\",\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541136298028\",\"nameEn\":\"tpep_pickup_datetime\",\"nameCh\":\"上车时间\",\"description\":null,\"obsLocation\":\"上车时间\",\"dataType\":\"TIMESTAMP\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":2,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"DATETIME\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541136298063\",\"nameEn\":\"tpep_dropoff_datetime\",\"nameCh\":\"下车时间\",\"description\":null,\"obsLocation\":\"下车时间\",\"dataType\":\"TIMESTAMP\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":3,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"DATETIME\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541136298098\",\"nameEn\":\"passenger_count\",\"nameCh\":\"乘客人数\",\"description\":null,\"obsLocation\":\"乘客人数\",\"dataType\":\"STRING\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":4,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"STRING\",\"qualityInfos\":[{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"ei_dlf_l00341563\",\"updateBy\":\"ei_dlf_l00341563\",\"createTime\":1622274591202,\"updateTime\":1622274591202,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"846326339438075904\",\"tableId\":\"767881541136298009\",\"attrId\":\"767881541136298098\",\"bizType\":\"TABLE_MODEL_ATTRIBUTE\",\"tenantId\":null,\"dataQualityId\":\"5\",\"dataQualityName\":\"字段空值\",\"alertConf\":\"${3}\u003e0.5\",\"resultDescription\":\"空值行数 : ${1}, 总行数 : ${2}, 空值率 : ${3}\",\"extendInfo\":null,\"codeTableInfo\":null,\"expression\":null,\"fromStandard\":null,\"showControl\":0,\"nameEn\":\"字段空值\",\"nameCh\":\"字段空值\",\"status\":null,\"lastL2Id\":null}],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541140492318\",\"nameEn\":\"trip_distance\",\"nameCh\":\"行驶距离\",\"description\":null,\"obsLocation\":\"行驶距离\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":5,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541140492353\",\"nameEn\":\"rate_code_id\",\"nameCh\":\"费率代码\",\"description\":null,\"obsLocation\":\"费率代码\",\"dataType\":\"BIGINT\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":6,\"tableModelId\":null,\"standRowId\":\"767881010837860352\",\"standRowName\":\"费率代码\",\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541140492388\",\"nameEn\":\"store_fwd_flag\",\"nameCh\":\"存储转发标识\",\"description\":null,\"obsLocation\":\"存储转发标识\",\"dataType\":\"STRING\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":7,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"STRING\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541140492423\",\"nameEn\":\"pu_location_id\",\"nameCh\":\"上车地点\",\"description\":null,\"obsLocation\":\"上车地点\",\"dataType\":\"STRING\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":8,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"STRING\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541144686621\",\"nameEn\":\"do_location_id\",\"nameCh\":\"下车地点\",\"description\":null,\"obsLocation\":\"下车地点\",\"dataType\":\"STRING\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":9,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"STRING\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541144686656\",\"nameEn\":\"payment_type\",\"nameCh\":\"付款方式代码\",\"description\":null,\"obsLocation\":\"付款方式代码\",\"dataType\":\"BIGINT\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":10,\"tableModelId\":null,\"standRowId\":\"767881011072741376\",\"standRowName\":\"付款方式\",\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541144686691\",\"nameEn\":\"fare_amount\",\"nameCh\":\"车费\",\"description\":null,\"obsLocation\":\"车费\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":11,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541144686726\",\"nameEn\":\"extra\",\"nameCh\":\"加收\",\"description\":null,\"obsLocation\":\"加收\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":12,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541148880926\",\"nameEn\":\"mta_tax\",\"nameCh\":\"MTA税\",\"description\":null,\"obsLocation\":\"MTA税\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":13,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541148880961\",\"nameEn\":\"tip_amount\",\"nameCh\":\"手续费\",\"description\":null,\"obsLocation\":\"手续费\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":14,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541148880996\",\"nameEn\":\"tolls_amount\",\"nameCh\":\"通行费\",\"description\":null,\"obsLocation\":\"通行费\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":15,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541148881031\",\"nameEn\":\"improvement_surcharge\",\"nameCh\":\"改善附加费\",\"description\":null,\"obsLocation\":\"改善附加费\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":16,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541153075209\",\"nameEn\":\"total_amount\",\"nameCh\":\"总车费\",\"description\":null,\"obsLocation\":\"总车费\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":17,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null}],\"relations\":[],\"reverseRelations\":[],\"mappings\":null,\"isPartition\":false,\"partition\":false,\"nameEn\":\"dwi_taxi_trip_data\",\"nameCh\":\"标准出行数据\",\"tagList\":[],\"lastL2Id\":\"767858832750817280\"}",
            "biz_info_obj": null,
            "biz_status": "PUBLISHED",
            "biz_type": "TABLE_MODE",
            "biz_version": 0,
            "create_by": "user_aaa",
            "directory_path": "城市交通/行程记录",
            "email": "tony7@hh.com",
            "id": "874242076399796224",
            "l1": "城市交通",
            "l2": "行程记录",
            "l3": "标准记录",
            "msg": "Fast Approval OK.",
            "name_ch": "标准出行数据",
            "name_en": "dwi_taxi_trip_data",
            "submit_time": "2021-08-09T10:45:53+08:00",
            "tenant_id": "0833a5737480d53b2f25c010dc1a7b88-workspace-9ce2cfd08fda4f3b95faa5ba65fa5ec3"
          },
          "attributes": [
            {
              "alias": "string",
              "data_type": "string",
              "data_type_extend": "string",
              "description": "string",
              "dimension_attribute_id": "string",
              "dimension_logic_table_id": "string",
              "domain_type": "NUMBER",
              "id": "string",
              "is_biz_primary": true,
              "is_partition_key": true,
              "is_primary_key": true,
              "name_ch": "string",
              "name_en": "string",
              "not_null": true,
              "ordinal": 0,
              "quality_infos": [
                {
                  "alert_conf": "string",
                  "attr_id": "string",
                  "biz_type": "TABLE_MODE",
                  "create_by": "string",
                  "create_time": "string",
                  "data_quality_id": "string",
                  "data_quality_name": "string",
                  "expression": "string",
                  "extend_info": "string",
                  "from_standard": true,
                  "id": "string",
                  "result_description": "string",
                  "show_control": 0,
                  "table_id": "string",
                  "update_by": "string",
                  "update_time": "string"
                }
              ],
              "secrecy_levels": [
                {
                  "create_by": "string",
                  "create_time": "string",
                  "description": "string",
                  "id": "string",
                  "name": "string",
                  "new_biz": {
                    "biz_id": "string",
                    "biz_info": "string",
                    "biz_type": "TABLE_MODE",
                    "biz_version": 0,
                    "create_time": "string",
                    "id": "string",
                    "status": "PUBLISHED",
                    "update_time": "string"
                  },
                  "slevel": 0,
                  "update_by": "string",
                  "update_time": "string",
                  "uuid": "string"
                }
              ],
              "self_defined_fields": [
                {
                  "fd_name_ch": "string",
                  "fd_name_en": "string",
                  "fd_value": "string",
                  "not_null": true
                }
              ],
              "stand_row_id": "string",
              "stand_row_name": "string"
            }
          ],
          "business_asset": "CREATE_SUCCESS",
          "code_table": {
            "code_table_fields": [
              {
                "code_table_field_values": [],
                "data_type": "STRING",
                "description": "",
                "name_ch": "编码",
                "name_en": "code",
                "ordinal": 1
              },
              {
                "code_table_field_values": [],
                "data_type": "STRING",
                "description": "",
                "name_ch": "值",
                "name_en": "value",
                "ordinal": 2
              }
            ],
            "description": "",
            "directory_id": "793889572823142400",
            "name_ch": "demo",
            "name_en": "demo",
            "tb_version": 0
          },
          "code_table_id": "string",
          "configs": "string",
          "create_by": "string",
          "create_time": "string",
          "data_quality": "CREATE_SUCCESS",
          "db_name": "string",
          "description": "string",
          "dev_physical_table": "CREATE_SUCCESS",
          "dev_version": "string",
          "dev_version_name": "string",
          "dimension_id": "string",
          "dimension_name": "string",
          "dimension_type": "COMMON",
          "dirty_out_database": "string",
          "dirty_out_prefix": "string",
          "dirty_out_suffix": "string",
          "dirty_out_switch": true,
          "distribute": "HASH",
          "distribute_column": "string",
          "dw_id": "string",
          "dw_name": "MRS_CONNECTION",
          "dw_type": "MRS_HIVE",
          "env_type": "INVALID_TYPE",
          "id": "string",
          "l1": "城市交通",
          "l1_id": "string",
          "l2": "行程记录",
          "l2_id": "873232716601204736",
          "l3": "标准记录",
          "l3_id": "string",
          "materialization": "CREATE_SUCCESS",
          "meta_data_link": "CREATE_SUCCESS",
          "model": {
            "biz_catalog_ids": null,
            "create_by": "ei_dgc",
            "create_time": "2022-03-16T15:06:59.333+08:00",
            "databases": null,
            "description": "this is an example.",
            "dw_type": "UNSPECIFIED",
            "frequent": false,
            "id": "953670725619867648",
            "is_physical": false,
            "level": null,
            "name": "test",
            "top": true,
            "type": "THIRD_NF",
            "update_by": "ei_dgc",
            "update_time": "2022-03-16T15:06:59.333+08:00"
          },
          "model_id": "string",
          "new_biz": {
            "biz_id": "string",
            "biz_info": "string",
            "biz_type": "TABLE_MODE",
            "biz_version": 0,
            "create_time": "string",
            "id": "string",
            "status": "PUBLISHED",
            "update_time": "string"
          },
          "obs_location": "string",
          "owner": "string",
          "partition_conf": "string",
          "physical_table": "CREATE_SUCCESS",
          "prod_version": "string",
          "prod_version_name": "string",
          "quality_id": "string",
          "queue_name": "string",
          "reversed": true,
          "schema": "string",
          "self_defined_fields": [
            {
              "fd_name_ch": "string",
              "fd_name_en": "string",
              "fd_value": "string",
              "not_null": true
            }
          ],
          "status": "PUBLISHED",
          "summary_status": "CREATE_SUCCESS",
          "table_type": "string",
          "tb_guid": "a268644b-31b6-42e5-84ec-e35c31b541a5",
          "tb_id": "string",
          "tb_logic_guid": "8948f715-3567-4684-9950-e3ed01e77121",
          "tb_logic_name": "string",
          "tb_name": "string",
          "technical_asset": "CREATE_SUCCESS",
          "update_time": "string"
        }
      ],
      "total": 0
    }
  }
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
