# CreateDesignDerivativeIndex

根据参数，新建衍生指标。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/design/derivative-indexs`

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
  --[N].approval_info.approval_status
    optional    string    body    业务审批状态，只读。
    枚举值：
      - DEVELOPING: 审核中
      - APPROVED: 审核通过
      - REJECT: 审核驳回
      - WITHDREW: 审核撤销
  --[N].approval_info.approval_time
    optional    string    body    审核时间。
  --[N].approval_info.approval_type
    optional    string    body    业务审核类型。
    枚举值：
      - PUBLISH: 发布
      - OFFLINE: 下线
  --[N].approval_info.approver
    optional    string    body    审核人。
  --[N].approval_info.biz_id
    optional    string    body    业务ID，ID字符串。
  --[N].approval_info.biz_info
    optional    string    body    序列化之后的业务详情，类型是string。
  --[N].approval_info.biz_info_obj
    optional    object    body    业务详情，类型是object。
  --[N].approval_info.biz_status
    optional    string    body    实体的发布状态，只读，创建和更新时无需填写。
    枚举值：
      - DRAFT: 草稿
      - PUBLISH_DEVELOPING: 发布待审核
      - PUBLISHED: 已发布
      - OFFLINE_DEVELOPING: 下线待审核
      - OFFLINE: 已下线
      - REJECT: 已驳回
  --[N].approval_info.biz_type
    optional    string    body    业务实体类型。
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
  --[N].approval_info.biz_version
    optional    integer    body    业务版本。
  --[N].approval_info.create_by
    optional    string    body    创建者。
  --[N].approval_info.directory_path
    optional    string    body    目录树。
  --[N].approval_info.email
    optional    string    body    审核人邮箱。
  --[N].approval_info.id
    optional    string    body    审批单ID，ID字符串。
  --[N].approval_info.l1
    optional    string    body    主题域分组中文名，只读，创建和更新时无需填写。
  --[N].approval_info.l2
    optional    string    body    主题域中文名，只读，创建和更新时无需填写。
  --[N].approval_info.l3
    optional    string    body    业务对象中文名，只读，创建和更新时无需填写。
  --[N].approval_info.msg
    optional    string    body    审核信息。
  --[N].approval_info.name_ch
    optional    string    body    业务中文名。
  --[N].approval_info.name_en
    optional    string    body    业务英文名。
  --[N].approval_info.submit_time
    optional    string    body    提交时间。
  --[N].approval_info.tenant_id
    optional    string    body    项目ID，获取方式参考接口路径参数“project_id”。
  --[N].atomic_index.approval_info.approval_status
    optional    string    body    业务审批状态，只读。
    枚举值：
      - DEVELOPING: 审核中
      - APPROVED: 审核通过
      - REJECT: 审核驳回
      - WITHDREW: 审核撤销
  --[N].atomic_index.approval_info.approval_time
    optional    string    body    审核时间。
  --[N].atomic_index.approval_info.approval_type
    optional    string    body    业务审核类型。
    枚举值：
      - PUBLISH: 发布
      - OFFLINE: 下线
  --[N].atomic_index.approval_info.approver
    optional    string    body    审核人。
  --[N].atomic_index.approval_info.biz_id
    optional    string    body    业务ID，ID字符串。
  --[N].atomic_index.approval_info.biz_info
    optional    string    body    序列化之后的业务详情，类型是string。
  --[N].atomic_index.approval_info.biz_info_obj
    optional    object    body    业务详情，类型是object。
  --[N].atomic_index.approval_info.biz_status
    optional    string    body    实体的发布状态，只读，创建和更新时无需填写。
    枚举值：
      - DRAFT: 草稿
      - PUBLISH_DEVELOPING: 发布待审核
      - PUBLISHED: 已发布
      - OFFLINE_DEVELOPING: 下线待审核
      - OFFLINE: 已下线
      - REJECT: 已驳回
  --[N].atomic_index.approval_info.biz_type
    optional    string    body    业务实体类型。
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
  --[N].atomic_index.approval_info.biz_version
    optional    integer    body    业务版本。
  --[N].atomic_index.approval_info.create_by
    optional    string    body    创建者。
  --[N].atomic_index.approval_info.directory_path
    optional    string    body    目录树。
  --[N].atomic_index.approval_info.email
    optional    string    body    审核人邮箱。
  --[N].atomic_index.approval_info.id
    optional    string    body    审批单ID，ID字符串。
  --[N].atomic_index.approval_info.l1
    optional    string    body    主题域分组中文名，只读，创建和更新时无需填写。
  --[N].atomic_index.approval_info.l2
    optional    string    body    主题域中文名，只读，创建和更新时无需填写。
  --[N].atomic_index.approval_info.l3
    optional    string    body    业务对象中文名，只读，创建和更新时无需填写。
  --[N].atomic_index.approval_info.msg
    optional    string    body    审核信息。
  --[N].atomic_index.approval_info.name_ch
    optional    string    body    业务中文名。
  --[N].atomic_index.approval_info.name_en
    optional    string    body    业务英文名。
  --[N].atomic_index.approval_info.submit_time
    optional    string    body    提交时间。
  --[N].atomic_index.approval_info.tenant_id
    optional    string    body    项目ID，获取方式参考接口路径参数“project_id”。
  --[N].atomic_index.biz_type
    optional    string    body    业务实体类型。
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
  --[N].atomic_index.cal_exp
    optional    string    body    计算表达式，形如'sum(${fact_column_id})'，其中fact_column_id表示引用事实表中的字段ID
  --[N].atomic_index.cal_fn_ids.[N]
    optional    array<string>    body    引用函数ID，ID字符串。
  --[N].atomic_index.create_by
    optional    string    body    创建人。
  --[N].atomic_index.create_time
    optional    string    body    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --[N].atomic_index.description
    optional    string    body    描述。
  --[N].atomic_index.dw_type
    optional    string    body    数据连接类型，对应表所在的数仓类型，取值可以为DLI、DWS、MRS_HIVE、POSTGRESQL、MRS_SPARK、CLICKHOUSE、MYSQL、ORACLE和DORIS等。
  --[N].atomic_index.field_ids.[N]
    optional    array<string>    body    字段ID信息，ID字符串。
  --[N].atomic_index.field_names.[N]
    optional    array<string>    body    字段名称信息。
  --[N].atomic_index.id
    optional    string    body    编码，ID字符串。
  --[N].atomic_index.l1
    optional    string    body    主题域分组中文名，只读，创建和更新时无需填写。
  --[N].atomic_index.l1_id
    optional    string    body    主题域分组ID，只读，ID字符串。
  --[N].atomic_index.l2
    optional    string    body    主题域中文名，只读，创建和更新时无需填写。
  --[N].atomic_index.l2_id
    optional    string    body    主题域ID，只读，创建和更新时无需填写。
  --[N].atomic_index.l3
    optional    string    body    业务对象中文名，只读，创建和更新时无需填写。
  --[N].atomic_index.l3_id
    optional    string    body    业务对象guid，ID字符串。
  --[N].atomic_index.name_ch
    optional    string    body    原子指标英文名。
  --[N].atomic_index.name_en
    optional    string    body    原子指标英文名。
  --[N].atomic_index.new_biz.biz_id
    optional    string    body    业务ID，ID字符串。
  --[N].atomic_index.new_biz.biz_info
    optional    string    body    业务对象信息。
  --[N].atomic_index.new_biz.biz_type
    optional    string    body    业务实体类型。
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
  --[N].atomic_index.new_biz.biz_version
    optional    integer    body    业务版本，只读。
  --[N].atomic_index.new_biz.create_time
    optional    string    body    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --[N].atomic_index.new_biz.id
    optional    string    body    ID信息，ID字符串。
  --[N].atomic_index.new_biz.status
    optional    string    body    实体的发布状态，只读，创建和更新时无需填写。
    枚举值：
      - DRAFT: 草稿
      - PUBLISH_DEVELOPING: 发布待审核
      - PUBLISHED: 已发布
      - OFFLINE_DEVELOPING: 下线待审核
      - OFFLINE: 已下线
      - REJECT: 已驳回
  --[N].atomic_index.new_biz.update_time
    optional    string    body    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --[N].atomic_index.status
    optional    string    body    实体的发布状态，只读，创建和更新时无需填写。
    枚举值：
      - DRAFT: 草稿
      - PUBLISH_DEVELOPING: 发布待审核
      - PUBLISHED: 已发布
      - OFFLINE_DEVELOPING: 下线待审核
      - OFFLINE: 已下线
      - REJECT: 已驳回
  --[N].atomic_index.table_id
    optional    string    body    事实表ID，ID字符串。
  --[N].atomic_index.tb_name
    optional    string    body    事实表名称。
  --[N].atomic_index.update_time
    optional    string    body    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --[N].atomic_index_id
    optional    string    body    原子指标ID，ID字符串。
  --[N].common_conditions.[N].cal_exp
    optional    string    body    计算表达式，形如'${table_id.column_id} > 1'，其中table_id表示引用字段所属表ID，column_id表示引用字段ID。
  --[N].common_conditions.[N].cal_fn_ids.[N]
    optional    array<string>    body    引用函数ID，ID字符串。
  --[N].common_conditions.[N].field_ids.[N]
    optional    array<string>    body    字段id信息，格式：table_id.field_id。
  --[N].common_conditions.[N].field_names.[N]
    optional    array<string>    body    字段名称信息，格式：表名称.字段名称。
  --[N].common_conditions.[N].front_configs
    optional    string    body    前端表达式配置，用于前端数据恢复。
  --[N].common_conditions.[N].id
    optional    string    body    通用限定ID，只读，ID字符串。
  --[N].common_conditions.[N].name
    optional    string    body    名称。
  --[N].create_by
    optional    string    body    创建人。
  --[N].create_time
    optional    string    body    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --[N].data_type
    optional    string    body    字段类型。
  --[N].description
    optional    string    body    描述，只读。
  --[N].dimension_groups.[N].biz_type
    optional    string    body    业务实体类型。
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
  --[N].dimension_groups.[N].dimension_id
    optional    string    body    维度ID，ID字符串。
  --[N].dimension_groups.[N].dw_type
    optional    string    body    数据连接类型。
  --[N].dimension_groups.[N].group_code
    optional    string    body    维度分组编码。
  --[N].dimension_groups.[N].group_id
    optional    string    body    维度分组ID。
  --[N].dimension_groups.[N].group_name
    optional    string    body    维度分组名称。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.alias
    optional    string    body    别名
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.code_table_field_id
    optional    string    body    码表属性ID，ID字符串。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.create_by
    optional    string    body    创建人。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.create_time
    optional    string    body    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.data_type
    optional    string    body    字段类型。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.data_type_extend
    optional    string    body    数据类型扩展字段。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.description
    optional    string    body    描述。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.dimension_id
    optional    string    body    维度ID，只读，ID字符串。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.domain_type
    optional    string    body    字段类型所属域。
    枚举值：
      - NUMBER: 数字类型
      - STRING: 字符类型
      - DATETIME: 日期类型
      - BLOB: 大对象(BLOB)
      - OTHER: 其它类型
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.id
    optional    string    body    编码，ID字符串。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.is_biz_primary
    optional    boolean    body    是否业务主键。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.is_partition_key
    optional    boolean    body    是否分区。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.is_primary_key
    optional    boolean    body    是否主键。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.name_ch
    optional    string    body    业务属性。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.name_en
    optional    string    body    字段名。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.not_null
    optional    boolean    body    是否不为空。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.ordinal
    optional    integer    body    序号。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].alert_conf
    optional    string    body    告警配置。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].attr_id
    optional    string    body    属性ID，只读，ID字符串。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].biz_type
    optional    string    body    业务实体类型。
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
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].create_by
    optional    string    body    创建人，只读。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].create_time
    optional    string    body    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].data_quality_id
    optional    string    body    质量ID，ID字符串。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].data_quality_name
    optional    string    body    质量名称。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].expression
    optional    string    body    正则相关校验规则中正则配置。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].extend_info
    optional    string    body    扩展信息。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].from_standard
    optional    boolean    body    是否来源于数据标准质量配置，只读。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].id
    optional    string    body    编码ID，ID字符串。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].result_description
    optional    string    body    结果说明。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].show_control
    optional    integer    body    是否要显示正则表达式。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].table_id
    optional    string    body    表ID，只读，ID字符串。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].update_by
    optional    string    body    更新人，只读。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].update_time
    optional    string    body    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].create_by
    optional    string    body    创建人。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].create_time
    optional    string    body    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].description
    optional    string    body    密级描述。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].id
    optional    string    body    密级ID，ID字符串。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].name
    optional    string    body    密级名。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.biz_id
    optional    string    body    业务ID，ID字符串。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.biz_info
    optional    string    body    业务对象信息。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.biz_type
    optional    string    body    业务实体类型。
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
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.biz_version
    optional    integer    body    业务版本，只读。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.create_time
    optional    string    body    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.id
    optional    string    body    ID信息，ID字符串。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.status
    optional    string    body    实体的发布状态，只读，创建和更新时无需填写。
    枚举值：
      - DRAFT: 草稿
      - PUBLISH_DEVELOPING: 发布待审核
      - PUBLISHED: 已发布
      - OFFLINE_DEVELOPING: 下线待审核
      - OFFLINE: 已下线
      - REJECT: 已驳回
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.update_time
    optional    string    body    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].slevel
    optional    integer    body    密级等级。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].update_by
    optional    string    body    更新人。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].update_time
    optional    string    body    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].uuid
    optional    string    body    数据安全主键。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.self_defined_fields.[N].fd_name_ch
    optional    string    body    自定义项中文名。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.self_defined_fields.[N].fd_name_en
    optional    string    body    自定义项英文名。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.self_defined_fields.[N].fd_value
    optional    string    body    属性值。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.self_defined_fields.[N].not_null
    optional    boolean    body    是否必填。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.stand_row_id
    optional    string    body    关联的数据标准的ID，ID字符串。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.stand_row_name
    optional    string    body    关联的数据标准名称，只读。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.status
    optional    string    body    实体的发布状态，只读，创建和更新时无需填写。
    枚举值：
      - DRAFT: 草稿
      - PUBLISH_DEVELOPING: 发布待审核
      - PUBLISHED: 已发布
      - OFFLINE_DEVELOPING: 下线待审核
      - OFFLINE: 已下线
      - REJECT: 已驳回
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.update_time
    optional    string    body    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr_id
    optional    string    body    属性ID，ID字符串。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr_name_ch
    optional    string    body    引用属性名称，只读。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr_name_en
    optional    string    body    引用属性编码。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attr_ids.[N]
    optional    array<string>    body    详情属性ID，ID字符串。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attr_name_chs.[N]
    optional    array<string>    body    详情属性中文，只读。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attr_name_ens.[N]
    optional    array<string>    body    详情属性英文。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].alias
    optional    string    body    别名
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].code_table_field_id
    optional    string    body    码表属性ID，ID字符串。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].create_by
    optional    string    body    创建人。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].create_time
    optional    string    body    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].data_type
    optional    string    body    字段类型。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].data_type_extend
    optional    string    body    数据类型扩展字段。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].description
    optional    string    body    描述。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].dimension_id
    optional    string    body    维度ID，只读，ID字符串。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].domain_type
    optional    string    body    字段类型所属域。
    枚举值：
      - NUMBER: 数字类型
      - STRING: 字符类型
      - DATETIME: 日期类型
      - BLOB: 大对象(BLOB)
      - OTHER: 其它类型
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].id
    optional    string    body    编码，ID字符串。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].is_biz_primary
    optional    boolean    body    是否业务主键。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].is_partition_key
    optional    boolean    body    是否分区。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].is_primary_key
    optional    boolean    body    是否主键。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].name_ch
    optional    string    body    业务属性。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].name_en
    optional    string    body    字段名。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].not_null
    optional    boolean    body    是否不为空。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].ordinal
    optional    integer    body    序号。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].alert_conf
    optional    string    body    告警配置。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].attr_id
    optional    string    body    属性ID，只读，ID字符串。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].biz_type
    optional    string    body    业务实体类型。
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
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].create_by
    optional    string    body    创建人，只读。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].create_time
    optional    string    body    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].data_quality_id
    optional    string    body    质量ID，ID字符串。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].data_quality_name
    optional    string    body    质量名称。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].expression
    optional    string    body    正则相关校验规则中正则配置。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].extend_info
    optional    string    body    扩展信息。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].from_standard
    optional    boolean    body    是否来源于数据标准质量配置，只读。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].id
    optional    string    body    编码ID，ID字符串。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].result_description
    optional    string    body    结果说明。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].show_control
    optional    integer    body    是否要显示正则表达式。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].table_id
    optional    string    body    表ID，只读，ID字符串。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].update_by
    optional    string    body    更新人，只读。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].update_time
    optional    string    body    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].create_by
    optional    string    body    创建人。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].create_time
    optional    string    body    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].description
    optional    string    body    密级描述。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].id
    optional    string    body    密级ID，ID字符串。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].name
    optional    string    body    密级名。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.biz_id
    optional    string    body    业务ID，ID字符串。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.biz_info
    optional    string    body    业务对象信息。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.biz_type
    optional    string    body    业务实体类型。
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
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.biz_version
    optional    integer    body    业务版本，只读。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.create_time
    optional    string    body    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.id
    optional    string    body    ID信息，ID字符串。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.status
    optional    string    body    实体的发布状态，只读，创建和更新时无需填写。
    枚举值：
      - DRAFT: 草稿
      - PUBLISH_DEVELOPING: 发布待审核
      - PUBLISHED: 已发布
      - OFFLINE_DEVELOPING: 下线待审核
      - OFFLINE: 已下线
      - REJECT: 已驳回
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.update_time
    optional    string    body    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].slevel
    optional    integer    body    密级等级。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].update_by
    optional    string    body    更新人。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].update_time
    optional    string    body    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].uuid
    optional    string    body    数据安全主键。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].self_defined_fields.[N].fd_name_ch
    optional    string    body    自定义项中文名。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].self_defined_fields.[N].fd_name_en
    optional    string    body    自定义项英文名。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].self_defined_fields.[N].fd_value
    optional    string    body    属性值。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].self_defined_fields.[N].not_null
    optional    boolean    body    是否必填。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].stand_row_id
    optional    string    body    关联的数据标准的ID，ID字符串。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].stand_row_name
    optional    string    body    关联的数据标准名称，只读。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].status
    optional    string    body    实体的发布状态，只读，创建和更新时无需填写。
    枚举值：
      - DRAFT: 草稿
      - PUBLISH_DEVELOPING: 发布待审核
      - PUBLISHED: 已发布
      - OFFLINE_DEVELOPING: 下线待审核
      - OFFLINE: 已下线
      - REJECT: 已驳回
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].update_time
    optional    string    body    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].hierarchies_id
    optional    string    body    层级ID，ID字符串。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].id
    optional    string    body    编码，ID字符串。
  --[N].dimension_groups.[N].hierarchies.[N].attrs.[N].level
    optional    integer    body    层次。
  --[N].dimension_groups.[N].hierarchies.[N].create_by
    optional    string    body    创建人。
  --[N].dimension_groups.[N].hierarchies.[N].create_time
    optional    string    body    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --[N].dimension_groups.[N].hierarchies.[N].id
    optional    string    body    编码，ID字符串。
  --[N].dimension_groups.[N].hierarchies.[N].name
    optional    string    body    层级名称。
  --[N].dimension_groups.[N].hierarchies.[N].update_by
    optional    string    body    更新人。
  --[N].dimension_groups.[N].hierarchies.[N].update_time
    optional    string    body    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --[N].dimension_groups.[N].hierarchies_id
    optional    string    body    维度层级ID，ID字符串。
  --[N].dimension_groups.[N].id
    optional    string    body    层级的ID，只读，ID字符串。
  --[N].dimension_groups.[N].l1
    optional    string    body    主题域分组中文名，只读，创建和更新时无需填写。
  --[N].dimension_groups.[N].l1_id
    optional    string    body    主题域分组ID，只读，ID字符串。
  --[N].dimension_groups.[N].l2
    optional    string    body    主题域中文名，只读，创建和更新时无需填写。
  --[N].dimension_groups.[N].l2_id
    optional    string    body    主题域ID，只读，创建和更新时无需填写。
  --[N].dimension_groups.[N].l3
    optional    string    body    业务对象中文名，只读，创建和更新时无需填写。
  --[N].dimension_groups.[N].l3_id
    optional    string    body    业务对象ID，只读，ID字符串。
  --[N].dimension_groups.[N].ordinal
    optional    integer    body    序号，只读。
  --[N].dimension_groups.[N].role
    optional    string    body    维度角色。
  --[N].id
    optional    string    body    编码，ID字符串。
  --[N].l1
    optional    string    body    主题域分组中文名，只读，创建和更新时无需填写。
  --[N].l1_id
    optional    string    body    主题域分组ID，只读，ID字符串。
  --[N].l2
    optional    string    body    主题域中文名，只读，创建和更新时无需填写。
  --[N].l2_id
    optional    string    body    主题域ID，只读，创建和更新时无需填写。
  --[N].l3
    optional    string    body    业务对象中文名，只读，创建和更新时无需填写。
  --[N].l3_id
    optional    string    body    业务对象guid，ID字符串。
  --[N].monitor.expression
    optional    string    body    告警表达式。
  --[N].monitor.front_configs
    optional    string    body    前端表达式配置，用于前端数据恢复。
  --[N].monitor.id
    optional    string    body    编码，ID字符串。
  --[N].monitor.metric_id
    optional    string    body    挂载指ID，ID字符串。
  --[N].monitor.metric_type
    optional    string    body    业务实体类型。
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
  --[N].monitor.other_compound_metric_ids.[N]
    optional    array<string>    body    其他复合指标ID，ID字符串。
  --[N].monitor.other_compound_metric_names.[N]
    optional    array<string>    body    其他复合指标名称。
  --[N].monitor.other_metric_ids.[N]
    optional    array<string>    body    其他指标ID，ID字符串。
  --[N].monitor.other_metric_names.[N]
    optional    array<string>    body    其他指标名称，只读。
  --[N].name_ch
    optional    string    body    中文名。
  --[N].name_en
    optional    string    body    字段名。
  --[N].new_biz.biz_id
    optional    string    body    业务ID，ID字符串。
  --[N].new_biz.biz_info
    optional    string    body    业务对象信息。
  --[N].new_biz.biz_type
    optional    string    body    业务实体类型。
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
  --[N].new_biz.biz_version
    optional    integer    body    业务版本，只读。
  --[N].new_biz.create_time
    optional    string    body    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --[N].new_biz.id
    optional    string    body    ID信息，ID字符串。
  --[N].new_biz.status
    optional    string    body    实体的发布状态，只读，创建和更新时无需填写。
    枚举值：
      - DRAFT: 草稿
      - PUBLISH_DEVELOPING: 发布待审核
      - PUBLISHED: 已发布
      - OFFLINE_DEVELOPING: 下线待审核
      - OFFLINE: 已下线
      - REJECT: 已驳回
  --[N].new_biz.update_time
    optional    string    body    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --[N].status
    optional    string    body    实体的发布状态，只读，创建和更新时无需填写。
    枚举值：
      - DRAFT: 草稿
      - PUBLISH_DEVELOPING: 发布待审核
      - PUBLISHED: 已发布
      - OFFLINE_DEVELOPING: 下线待审核
      - OFFLINE: 已下线
      - REJECT: 已驳回
  --[N].summary_table_id
    optional    string    body    汇总表ID，只读，ID字符串。
  --[N].time_condition_id
    optional    string    body    时间限定ID，ID字符串。
  --[N].time_condition_name
    optional    string    body    时间限定名称，只读。
  --[N].time_field_id
    optional    string    body    时间限定关联字段ID，ID字符串。
  --[N].time_field_name
    optional    string    body    时间限定关联字段名称，只读。
  --[N].update_time
    optional    string    body    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
```

## 请求示例

1. 执行 `hcloud DataArtsStudio CreateDesignDerivativeIndex --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio CreateDesignDerivativeIndex --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "approval_info": {
      "approval_status": "value",
      "approval_time": "value",
      "approval_type": "value",
      "approver": "value",
      "biz_id": "value",
      "biz_info": "value",
      "biz_info_obj": "value",
      "biz_status": "value",
      "biz_type": "value",
      "biz_version": 1,
      "create_by": "value",
      "directory_path": "value",
      "email": "value",
      "id": "value",
      "l1": "value",
      "l2": "value",
      "l3": "value",
      "msg": "value",
      "name_ch": "value",
      "name_en": "value",
      "submit_time": "value",
      "tenant_id": "value"
    },
    "atomic_index": {
      "approval_info": {
        "approval_status": "value",
        "approval_time": "value",
        "approval_type": "value",
        "approver": "value",
        "biz_id": "value",
        "biz_info": "value",
        "biz_info_obj": "value",
        "biz_status": "value",
        "biz_type": "value",
        "biz_version": 1,
        "create_by": "value",
        "directory_path": "value",
        "email": "value",
        "id": "value",
        "l1": "value",
        "l2": "value",
        "l3": "value",
        "msg": "value",
        "name_ch": "value",
        "name_en": "value",
        "submit_time": "value",
        "tenant_id": "value"
      },
      "biz_type": "value",
      "cal_exp": "value",
      "cal_fn_ids": [
        {}
      ],
      "create_by": "value",
      "create_time": "value",
      "description": "value",
      "dw_type": "value",
      "field_ids": [
        {}
      ],
      "field_names": [
        {}
      ],
      "id": "value",
      "l1": "value",
      "l1_id": "value",
      "l2": "value",
      "l2_id": "value",
      "l3": "value",
      "l3_id": "value",
      "name_ch": "value",
      "name_en": "value",
      "new_biz": {
        "biz_id": "value",
        "biz_info": "value",
        "biz_type": "value",
        "biz_version": 1,
        "create_time": "value",
        "id": "value",
        "status": "value",
        "update_time": "value"
      },
      "status": "value",
      "table_id": "value",
      "tb_name": "value",
      "update_time": "value"
    },
    "atomic_index_id": "value",
    "common_conditions": [
      {
        "cal_exp": "value",
        "cal_fn_ids": [
          {}
        ],
        "field_ids": [
          {}
        ],
        "field_names": [
          {}
        ],
        "front_configs": "value",
        "id": "value",
        "name": "value"
      }
    ],
    "create_by": "value",
    "create_time": "value",
    "data_type": "value",
    "description": "value",
    "dimension_groups": [
      {
        "biz_type": "value",
        "dimension_id": "value",
        "dw_type": "value",
        "group_code": "value",
        "group_id": "value",
        "group_name": "value",
        "hierarchies": [
          {
            "attrs": [
              {
                "attr": {
                  "alias": "value",
                  "code_table_field_id": "value",
                  "create_by": "value",
                  "create_time": "value",
                  "data_type": "value",
                  "data_type_extend": "value",
                  "description": "value",
                  "dimension_id": "value",
                  "domain_type": "value",
                  "id": "value",
                  "is_biz_primary": true,
                  "is_partition_key": true,
                  "is_primary_key": true,
                  "name_ch": "value",
                  "name_en": "value",
                  "not_null": true,
                  "ordinal": 1,
                  "quality_infos": [
                    {
                      "alert_conf": "value",
                      "attr_id": "value",
                      "biz_type": "value",
                      "create_by": "value",
                      "create_time": "value",
                      "data_quality_id": "value",
                      "data_quality_name": "value",
                      "expression": "value",
                      "extend_info": "value",
                      "from_standard": true,
                      "id": "value",
                      "result_description": "value",
                      "show_control": 1,
                      "table_id": "value",
                      "update_by": "value",
                      "update_time": "value"
                    }
                  ],
                  "secrecy_levels": [
                    {
                      "create_by": "value",
                      "create_time": "value",
                      "description": "value",
                      "id": "value",
                      "name": "value",
                      "new_biz": {
                        "biz_id": "value",
                        "biz_info": "value",
                        "biz_type": "value",
                        "biz_version": 1,
                        "create_time": "value",
                        "id": "value",
                        "status": "value",
                        "update_time": "value"
                      },
                      "slevel": 1,
                      "update_by": "value",
                      "update_time": "value",
                      "uuid": "value"
                    }
                  ],
                  "self_defined_fields": [
                    {
                      "fd_name_ch": "value",
                      "fd_name_en": "value",
                      "fd_value": "value",
                      "not_null": true
                    }
                  ],
                  "stand_row_id": "value",
                  "stand_row_name": "value",
                  "status": "value",
                  "update_time": "value"
                },
                "attr_id": "value",
                "attr_name_ch": "value",
                "attr_name_en": "value",
                "detail_attr_ids": [
                  {}
                ],
                "detail_attr_name_chs": [
                  {}
                ],
                "detail_attr_name_ens": [
                  {}
                ],
                "detail_attrs": [
                  {
                    "alias": "value",
                    "code_table_field_id": "value",
                    "create_by": "value",
                    "create_time": "value",
                    "data_type": "value",
                    "data_type_extend": "value",
                    "description": "value",
                    "dimension_id": "value",
                    "domain_type": "value",
                    "id": "value",
                    "is_biz_primary": true,
                    "is_partition_key": true,
                    "is_primary_key": true,
                    "name_ch": "value",
                    "name_en": "value",
                    "not_null": true,
                    "ordinal": 1,
                    "quality_infos": [
                      {
                        "alert_conf": "value",
                        "attr_id": "value",
                        "biz_type": "value",
                        "create_by": "value",
                        "create_time": "value",
                        "data_quality_id": "value",
                        "data_quality_name": "value",
                        "expression": "value",
                        "extend_info": "value",
                        "from_standard": true,
                        "id": "value",
                        "result_description": "value",
                        "show_control": 1,
                        "table_id": "value",
                        "update_by": "value",
                        "update_time": "value"
                      }
                    ],
                    "secrecy_levels": [
                      {
                        "create_by": "value",
                        "create_time": "value",
                        "description": "value",
                        "id": "value",
                        "name": "value",
                        "new_biz": {
                          "biz_id": "value",
                          "biz_info": "value",
                          "biz_type": "value",
                          "biz_version": 1,
                          "create_time": "value",
                          "id": "value",
                          "status": "value",
                          "update_time": "value"
                        },
                        "slevel": 1,
                        "update_by": "value",
                        "update_time": "value",
                        "uuid": "value"
                      }
                    ],
                    "self_defined_fields": [
                      {
                        "fd_name_ch": "value",
                        "fd_name_en": "value",
                        "fd_value": "value",
                        "not_null": true
                      }
                    ],
                    "stand_row_id": "value",
                    "stand_row_name": "value",
                    "status": "value",
                    "update_time": "value"
                  }
                ],
                "hierarchies_id": "value",
                "id": "value",
                "level": 1
              }
            ],
            "create_by": "value",
            "create_time": "value",
            "id": "value",
            "name": "value",
            "update_by": "value",
            "update_time": "value"
          }
        ],
        "hierarchies_id": "value",
        "id": "value",
        "l1": "value",
        "l1_id": "value",
        "l2": "value",
        "l2_id": "value",
        "l3": "value",
        "l3_id": "value",
        "ordinal": 1,
        "role": "value"
      }
    ],
    "id": "value",
    "l1": "value",
    "l1_id": "value",
    "l2": "value",
    "l2_id": "value",
    "l3": "value",
    "l3_id": "value",
    "monitor": {
      "expression": "value",
      "front_configs": "value",
      "id": "value",
      "metric_id": "value",
      "metric_type": "value",
      "other_compound_metric_ids": [
        {}
      ],
      "other_compound_metric_names": [
        {}
      ],
      "other_metric_ids": [
        {}
      ],
      "other_metric_names": [
        {}
      ]
    },
    "name_ch": "value",
    "name_en": "value",
    "new_biz": {
      "biz_id": "value",
      "biz_info": "value",
      "biz_type": "value",
      "biz_version": 1,
      "create_time": "value",
      "id": "value",
      "status": "value",
      "update_time": "value"
    },
    "status": "value",
    "summary_table_id": "value",
    "time_condition_id": "value",
    "time_condition_name": "value",
    "time_field_id": "value",
    "time_field_name": "value",
    "update_time": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio CreateDesignDerivativeIndex --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.value.id
    string    批量审批ID，ID字符串。
  data.value.tenant_id
    string    项目ID。
  data.value.group_id
    string    组ID，ID字符串。
  data.value.biz_name
    string    业务名。
  data.value.biz_id
    string    业务ID，ID字符串。
  data.value.operation_status
    string    操作结果类型枚举。RUNNING(运行中)、SUCCESS(操作成功)、FAILED(操作失败)。
    枚举值：
      - RUNNING: 运行中
      - SUCCESS: 操作成功
      - FAILED: 操作失败
  data.value.operation_type
    string    类型。
  data.value.biz_info
    string    业务详情。
  data.value.create_by
    string    创建人。
  data.value.remark
    string    remark信息。
  data.value.total
    integer    总数。
  data.value.success
    integer    操作成功个数。
  data.value.failed
    integer    操作失败个数。
  data.value.rate
    string    当前进度。
  data.value.logs
    string    日志。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "value": {
      "biz_id": "string",
      "biz_info": "string",
      "biz_name": "string",
      "create_by": "string",
      "failed": 0,
      "group_id": "string",
      "groups": [
        null
      ],
      "id": "string",
      "logs": "string",
      "operation_status": "RUNNING",
      "operation_type": "string",
      "rate": "string",
      "remark": "string",
      "success": 0,
      "tenant_id": "string",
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
