# UpdateDesignDerivativeIndex

根据传入参数，更新衍生指标。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`PUT /v2/{{project_id}}/design/derivative-indexs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    工作空间ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
  --X-Project-Id
    optional    string    header    项目ID，获取方法请参见[项目ID和账号ID](projectid_accountid.xml)。
    
    多project场景采用AK/SK认证的接口请求，则该字段必选。
  --atomic_index_id
    required    string    body    原子指标ID，ID字符串。
  --l3_id
    required    string    body    业务对象guid，ID字符串。
  --name_ch
    required    string    body    中文名。
  --name_en
    required    string    body    字段名。
  --approval_info.approval_status
    optional    string    body    业务审批状态，只读。
    枚举值：
      - DEVELOPING: 审核中
      - APPROVED: 审核通过
      - REJECT: 审核驳回
      - WITHDREW: 审核撤销
  --approval_info.approval_time
    optional    string    body    审核时间。
  --approval_info.approval_type
    optional    string    body    业务审核类型。
    枚举值：
      - PUBLISH: 发布
      - OFFLINE: 下线
  --approval_info.approver
    optional    string    body    审核人。
  --approval_info.biz_id
    optional    string    body    业务ID，ID字符串。
  --approval_info.biz_info
    optional    string    body    序列化之后的业务详情，类型是string。
  --approval_info.biz_info_obj
    optional    object    body    业务详情，类型是object。
  --approval_info.biz_status
    optional    string    body    实体的发布状态，只读，创建和更新时无需填写。
    枚举值：
      - DRAFT: 草稿
      - PUBLISH_DEVELOPING: 发布待审核
      - PUBLISHED: 已发布
      - OFFLINE_DEVELOPING: 下线待审核
      - OFFLINE: 已下线
      - REJECT: 已驳回
  --approval_info.biz_type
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
  --approval_info.biz_version
    optional    integer    body    业务版本。
  --approval_info.create_by
    optional    string    body    创建者。
  --approval_info.directory_path
    optional    string    body    目录树。
  --approval_info.email
    optional    string    body    审核人邮箱。
  --approval_info.id
    optional    string    body    审批单ID，ID字符串。
  --approval_info.l1
    optional    string    body    主题域分组中文名，只读，创建和更新时无需填写。
  --approval_info.l2
    optional    string    body    主题域中文名，只读，创建和更新时无需填写。
  --approval_info.l3
    optional    string    body    业务对象中文名，只读，创建和更新时无需填写。
  --approval_info.msg
    optional    string    body    审核信息。
  --approval_info.name_ch
    optional    string    body    业务中文名。
  --approval_info.name_en
    optional    string    body    业务英文名。
  --approval_info.submit_time
    optional    string    body    提交时间。
  --approval_info.tenant_id
    optional    string    body    项目ID，获取方式参考接口路径参数“project_id”。
  --atomic_index.approval_info.approval_status
    optional    string    body    业务审批状态，只读。
    枚举值：
      - DEVELOPING: 审核中
      - APPROVED: 审核通过
      - REJECT: 审核驳回
      - WITHDREW: 审核撤销
  --atomic_index.approval_info.approval_time
    optional    string    body    审核时间。
  --atomic_index.approval_info.approval_type
    optional    string    body    业务审核类型。
    枚举值：
      - PUBLISH: 发布
      - OFFLINE: 下线
  --atomic_index.approval_info.approver
    optional    string    body    审核人。
  --atomic_index.approval_info.biz_id
    optional    string    body    业务ID，ID字符串。
  --atomic_index.approval_info.biz_info
    optional    string    body    序列化之后的业务详情，类型是string。
  --atomic_index.approval_info.biz_info_obj
    optional    object    body    业务详情，类型是object。
  --atomic_index.approval_info.biz_status
    optional    string    body    实体的发布状态，只读，创建和更新时无需填写。
    枚举值：
      - DRAFT: 草稿
      - PUBLISH_DEVELOPING: 发布待审核
      - PUBLISHED: 已发布
      - OFFLINE_DEVELOPING: 下线待审核
      - OFFLINE: 已下线
      - REJECT: 已驳回
  --atomic_index.approval_info.biz_type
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
  --atomic_index.approval_info.biz_version
    optional    integer    body    业务版本。
  --atomic_index.approval_info.create_by
    optional    string    body    创建者。
  --atomic_index.approval_info.directory_path
    optional    string    body    目录树。
  --atomic_index.approval_info.email
    optional    string    body    审核人邮箱。
  --atomic_index.approval_info.id
    optional    string    body    审批单ID，ID字符串。
  --atomic_index.approval_info.l1
    optional    string    body    主题域分组中文名，只读，创建和更新时无需填写。
  --atomic_index.approval_info.l2
    optional    string    body    主题域中文名，只读，创建和更新时无需填写。
  --atomic_index.approval_info.l3
    optional    string    body    业务对象中文名，只读，创建和更新时无需填写。
  --atomic_index.approval_info.msg
    optional    string    body    审核信息。
  --atomic_index.approval_info.name_ch
    optional    string    body    业务中文名。
  --atomic_index.approval_info.name_en
    optional    string    body    业务英文名。
  --atomic_index.approval_info.submit_time
    optional    string    body    提交时间。
  --atomic_index.approval_info.tenant_id
    optional    string    body    项目ID，获取方式参考接口路径参数“project_id”。
  --atomic_index.biz_type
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
  --atomic_index.cal_exp
    optional    string    body    计算表达式，形如'sum(${fact_column_id})'，其中fact_column_id表示引用事实表中的字段ID
  --atomic_index.cal_fn_ids.[N]
    optional    array<string>    body    引用函数ID，ID字符串。
  --atomic_index.create_by
    optional    string    body    创建人。
  --atomic_index.create_time
    optional    string    body    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --atomic_index.description
    optional    string    body    描述。
  --atomic_index.dw_type
    optional    string    body    数据连接类型，对应表所在的数仓类型，取值可以为DLI、DWS、MRS_HIVE、POSTGRESQL、MRS_SPARK、CLICKHOUSE、MYSQL、ORACLE和DORIS等。
  --atomic_index.field_ids.[N]
    optional    array<string>    body    字段ID信息，ID字符串。
  --atomic_index.field_names.[N]
    optional    array<string>    body    字段名称信息。
  --atomic_index.id
    optional    string    body    编码，ID字符串。
  --atomic_index.l1
    optional    string    body    主题域分组中文名，只读，创建和更新时无需填写。
  --atomic_index.l1_id
    optional    string    body    主题域分组ID，只读，ID字符串。
  --atomic_index.l2
    optional    string    body    主题域中文名，只读，创建和更新时无需填写。
  --atomic_index.l2_id
    optional    string    body    主题域ID，只读，创建和更新时无需填写。
  --atomic_index.l3
    optional    string    body    业务对象中文名，只读，创建和更新时无需填写。
  --atomic_index.l3_id
    optional    string    body    业务对象guid，ID字符串。
  --atomic_index.name_ch
    optional    string    body    原子指标英文名。
  --atomic_index.name_en
    optional    string    body    原子指标英文名。
  --atomic_index.new_biz.biz_id
    optional    string    body    业务ID，ID字符串。
  --atomic_index.new_biz.biz_info
    optional    string    body    业务对象信息。
  --atomic_index.new_biz.biz_type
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
  --atomic_index.new_biz.biz_version
    optional    integer    body    业务版本，只读。
  --atomic_index.new_biz.create_time
    optional    string    body    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --atomic_index.new_biz.id
    optional    string    body    ID信息，ID字符串。
  --atomic_index.new_biz.status
    optional    string    body    实体的发布状态，只读，创建和更新时无需填写。
    枚举值：
      - DRAFT: 草稿
      - PUBLISH_DEVELOPING: 发布待审核
      - PUBLISHED: 已发布
      - OFFLINE_DEVELOPING: 下线待审核
      - OFFLINE: 已下线
      - REJECT: 已驳回
  --atomic_index.new_biz.update_time
    optional    string    body    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --atomic_index.status
    optional    string    body    实体的发布状态，只读，创建和更新时无需填写。
    枚举值：
      - DRAFT: 草稿
      - PUBLISH_DEVELOPING: 发布待审核
      - PUBLISHED: 已发布
      - OFFLINE_DEVELOPING: 下线待审核
      - OFFLINE: 已下线
      - REJECT: 已驳回
  --atomic_index.table_id
    optional    string    body    事实表ID，ID字符串。
  --atomic_index.tb_name
    optional    string    body    事实表名称。
  --atomic_index.update_time
    optional    string    body    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --common_conditions.[N].cal_exp
    optional    string    body    计算表达式，形如'${table_id.column_id} > 1'，其中table_id表示引用字段所属表ID，column_id表示引用字段ID。
  --common_conditions.[N].cal_fn_ids.[N]
    optional    array<string>    body    引用函数ID，ID字符串。
  --common_conditions.[N].field_ids.[N]
    optional    array<string>    body    字段id信息，格式：table_id.field_id。
  --common_conditions.[N].field_names.[N]
    optional    array<string>    body    字段名称信息，格式：表名称.字段名称。
  --common_conditions.[N].front_configs
    optional    string    body    前端表达式配置，用于前端数据恢复。
  --common_conditions.[N].id
    optional    string    body    通用限定ID，只读，ID字符串。
  --common_conditions.[N].name
    optional    string    body    名称。
  --create_by
    optional    string    body    创建人。
  --create_time
    optional    string    body    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --data_type
    optional    string    body    字段类型。
  --description
    optional    string    body    描述，只读。
  --dimension_groups.[N].biz_type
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
  --dimension_groups.[N].dimension_id
    optional    string    body    维度ID，ID字符串。
  --dimension_groups.[N].dw_type
    optional    string    body    数据连接类型。
  --dimension_groups.[N].group_code
    optional    string    body    维度分组编码。
  --dimension_groups.[N].group_id
    optional    string    body    维度分组ID。
  --dimension_groups.[N].group_name
    optional    string    body    维度分组名称。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].attr.alias
    optional    string    body    别名
  --dimension_groups.[N].hierarchies.[N].attrs.[N].attr.code_table_field_id
    optional    string    body    码表属性ID，ID字符串。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].attr.create_by
    optional    string    body    创建人。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].attr.create_time
    optional    string    body    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].attr.data_type
    optional    string    body    字段类型。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].attr.data_type_extend
    optional    string    body    数据类型扩展字段。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].attr.description
    optional    string    body    描述。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].attr.dimension_id
    optional    string    body    维度ID，只读，ID字符串。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].attr.domain_type
    optional    string    body    字段类型所属域。
    枚举值：
      - NUMBER: 数字类型
      - STRING: 字符类型
      - DATETIME: 日期类型
      - BLOB: 大对象(BLOB)
      - OTHER: 其它类型
  --dimension_groups.[N].hierarchies.[N].attrs.[N].attr.id
    optional    string    body    编码，ID字符串。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].attr.is_biz_primary
    optional    boolean    body    是否业务主键。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].attr.is_partition_key
    optional    boolean    body    是否分区。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].attr.is_primary_key
    optional    boolean    body    是否主键。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].attr.name_ch
    optional    string    body    业务属性。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].attr.name_en
    optional    string    body    字段名。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].attr.not_null
    optional    boolean    body    是否不为空。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].attr.ordinal
    optional    integer    body    序号。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].alert_conf
    optional    string    body    告警配置。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].attr_id
    optional    string    body    属性ID，只读，ID字符串。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].biz_type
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
  --dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].create_by
    optional    string    body    创建人，只读。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].create_time
    optional    string    body    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].data_quality_id
    optional    string    body    质量ID，ID字符串。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].data_quality_name
    optional    string    body    质量名称。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].expression
    optional    string    body    正则相关校验规则中正则配置。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].extend_info
    optional    string    body    扩展信息。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].from_standard
    optional    boolean    body    是否来源于数据标准质量配置，只读。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].id
    optional    string    body    编码ID，ID字符串。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].result_description
    optional    string    body    结果说明。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].show_control
    optional    integer    body    是否要显示正则表达式。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].table_id
    optional    string    body    表ID，只读，ID字符串。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].update_by
    optional    string    body    更新人，只读。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].update_time
    optional    string    body    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].create_by
    optional    string    body    创建人。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].create_time
    optional    string    body    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].description
    optional    string    body    密级描述。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].id
    optional    string    body    密级ID，ID字符串。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].name
    optional    string    body    密级名。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.biz_id
    optional    string    body    业务ID，ID字符串。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.biz_info
    optional    string    body    业务对象信息。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.biz_type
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
  --dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.biz_version
    optional    integer    body    业务版本，只读。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.create_time
    optional    string    body    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.id
    optional    string    body    ID信息，ID字符串。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.status
    optional    string    body    实体的发布状态，只读，创建和更新时无需填写。
    枚举值：
      - DRAFT: 草稿
      - PUBLISH_DEVELOPING: 发布待审核
      - PUBLISHED: 已发布
      - OFFLINE_DEVELOPING: 下线待审核
      - OFFLINE: 已下线
      - REJECT: 已驳回
  --dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.update_time
    optional    string    body    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].slevel
    optional    integer    body    密级等级。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].update_by
    optional    string    body    更新人。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].update_time
    optional    string    body    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].uuid
    optional    string    body    数据安全主键。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].attr.self_defined_fields.[N].fd_name_ch
    optional    string    body    自定义项中文名。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].attr.self_defined_fields.[N].fd_name_en
    optional    string    body    自定义项英文名。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].attr.self_defined_fields.[N].fd_value
    optional    string    body    属性值。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].attr.self_defined_fields.[N].not_null
    optional    boolean    body    是否必填。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].attr.stand_row_id
    optional    string    body    关联的数据标准的ID，ID字符串。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].attr.stand_row_name
    optional    string    body    关联的数据标准名称，只读。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].attr.status
    optional    string    body    实体的发布状态，只读，创建和更新时无需填写。
    枚举值：
      - DRAFT: 草稿
      - PUBLISH_DEVELOPING: 发布待审核
      - PUBLISHED: 已发布
      - OFFLINE_DEVELOPING: 下线待审核
      - OFFLINE: 已下线
      - REJECT: 已驳回
  --dimension_groups.[N].hierarchies.[N].attrs.[N].attr.update_time
    optional    string    body    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].attr_id
    optional    string    body    属性ID，ID字符串。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].attr_name_ch
    optional    string    body    引用属性名称，只读。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].attr_name_en
    optional    string    body    引用属性编码。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attr_ids.[N]
    optional    array<string>    body    详情属性ID，ID字符串。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attr_name_chs.[N]
    optional    array<string>    body    详情属性中文，只读。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attr_name_ens.[N]
    optional    array<string>    body    详情属性英文。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].alias
    optional    string    body    别名
  --dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].code_table_field_id
    optional    string    body    码表属性ID，ID字符串。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].create_by
    optional    string    body    创建人。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].create_time
    optional    string    body    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].data_type
    optional    string    body    字段类型。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].data_type_extend
    optional    string    body    数据类型扩展字段。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].description
    optional    string    body    描述。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].dimension_id
    optional    string    body    维度ID，只读，ID字符串。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].domain_type
    optional    string    body    字段类型所属域。
    枚举值：
      - NUMBER: 数字类型
      - STRING: 字符类型
      - DATETIME: 日期类型
      - BLOB: 大对象(BLOB)
      - OTHER: 其它类型
  --dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].id
    optional    string    body    编码，ID字符串。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].is_biz_primary
    optional    boolean    body    是否业务主键。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].is_partition_key
    optional    boolean    body    是否分区。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].is_primary_key
    optional    boolean    body    是否主键。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].name_ch
    optional    string    body    业务属性。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].name_en
    optional    string    body    字段名。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].not_null
    optional    boolean    body    是否不为空。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].ordinal
    optional    integer    body    序号。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].alert_conf
    optional    string    body    告警配置。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].attr_id
    optional    string    body    属性ID，只读，ID字符串。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].biz_type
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
  --dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].create_by
    optional    string    body    创建人，只读。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].create_time
    optional    string    body    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].data_quality_id
    optional    string    body    质量ID，ID字符串。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].data_quality_name
    optional    string    body    质量名称。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].expression
    optional    string    body    正则相关校验规则中正则配置。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].extend_info
    optional    string    body    扩展信息。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].from_standard
    optional    boolean    body    是否来源于数据标准质量配置，只读。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].id
    optional    string    body    编码ID，ID字符串。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].result_description
    optional    string    body    结果说明。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].show_control
    optional    integer    body    是否要显示正则表达式。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].table_id
    optional    string    body    表ID，只读，ID字符串。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].update_by
    optional    string    body    更新人，只读。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].update_time
    optional    string    body    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].create_by
    optional    string    body    创建人。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].create_time
    optional    string    body    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].description
    optional    string    body    密级描述。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].id
    optional    string    body    密级ID，ID字符串。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].name
    optional    string    body    密级名。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.biz_id
    optional    string    body    业务ID，ID字符串。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.biz_info
    optional    string    body    业务对象信息。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.biz_type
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
  --dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.biz_version
    optional    integer    body    业务版本，只读。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.create_time
    optional    string    body    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.id
    optional    string    body    ID信息，ID字符串。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.status
    optional    string    body    实体的发布状态，只读，创建和更新时无需填写。
    枚举值：
      - DRAFT: 草稿
      - PUBLISH_DEVELOPING: 发布待审核
      - PUBLISHED: 已发布
      - OFFLINE_DEVELOPING: 下线待审核
      - OFFLINE: 已下线
      - REJECT: 已驳回
  --dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.update_time
    optional    string    body    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].slevel
    optional    integer    body    密级等级。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].update_by
    optional    string    body    更新人。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].update_time
    optional    string    body    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].uuid
    optional    string    body    数据安全主键。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].self_defined_fields.[N].fd_name_ch
    optional    string    body    自定义项中文名。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].self_defined_fields.[N].fd_name_en
    optional    string    body    自定义项英文名。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].self_defined_fields.[N].fd_value
    optional    string    body    属性值。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].self_defined_fields.[N].not_null
    optional    boolean    body    是否必填。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].stand_row_id
    optional    string    body    关联的数据标准的ID，ID字符串。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].stand_row_name
    optional    string    body    关联的数据标准名称，只读。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].status
    optional    string    body    实体的发布状态，只读，创建和更新时无需填写。
    枚举值：
      - DRAFT: 草稿
      - PUBLISH_DEVELOPING: 发布待审核
      - PUBLISHED: 已发布
      - OFFLINE_DEVELOPING: 下线待审核
      - OFFLINE: 已下线
      - REJECT: 已驳回
  --dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].update_time
    optional    string    body    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].hierarchies_id
    optional    string    body    层级ID，ID字符串。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].id
    optional    string    body    编码，ID字符串。
  --dimension_groups.[N].hierarchies.[N].attrs.[N].level
    optional    integer    body    层次。
  --dimension_groups.[N].hierarchies.[N].create_by
    optional    string    body    创建人。
  --dimension_groups.[N].hierarchies.[N].create_time
    optional    string    body    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --dimension_groups.[N].hierarchies.[N].id
    optional    string    body    编码，ID字符串。
  --dimension_groups.[N].hierarchies.[N].name
    optional    string    body    层级名称。
  --dimension_groups.[N].hierarchies.[N].update_by
    optional    string    body    更新人。
  --dimension_groups.[N].hierarchies.[N].update_time
    optional    string    body    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --dimension_groups.[N].hierarchies_id
    optional    string    body    维度层级ID，ID字符串。
  --dimension_groups.[N].id
    optional    string    body    层级的ID，只读，ID字符串。
  --dimension_groups.[N].l1
    optional    string    body    主题域分组中文名，只读，创建和更新时无需填写。
  --dimension_groups.[N].l1_id
    optional    string    body    主题域分组ID，只读，ID字符串。
  --dimension_groups.[N].l2
    optional    string    body    主题域中文名，只读，创建和更新时无需填写。
  --dimension_groups.[N].l2_id
    optional    string    body    主题域ID，只读，创建和更新时无需填写。
  --dimension_groups.[N].l3
    optional    string    body    业务对象中文名，只读，创建和更新时无需填写。
  --dimension_groups.[N].l3_id
    optional    string    body    业务对象ID，只读，ID字符串。
  --dimension_groups.[N].ordinal
    optional    integer    body    序号，只读。
  --dimension_groups.[N].role
    optional    string    body    维度角色。
  --id
    optional    string    body    编码，ID字符串。
  --l1
    optional    string    body    主题域分组中文名，只读，创建和更新时无需填写。
  --l1_id
    optional    string    body    主题域分组ID，只读，ID字符串。
  --l2
    optional    string    body    主题域中文名，只读，创建和更新时无需填写。
  --l2_id
    optional    string    body    主题域ID，只读，创建和更新时无需填写。
  --l3
    optional    string    body    业务对象中文名，只读，创建和更新时无需填写。
  --monitor.expression
    optional    string    body    告警表达式。
  --monitor.front_configs
    optional    string    body    前端表达式配置，用于前端数据恢复。
  --monitor.id
    optional    string    body    编码，ID字符串。
  --monitor.metric_id
    optional    string    body    挂载指ID，ID字符串。
  --monitor.metric_type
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
  --monitor.other_compound_metric_ids.[N]
    optional    array<string>    body    其他复合指标ID，ID字符串。
  --monitor.other_compound_metric_names.[N]
    optional    array<string>    body    其他复合指标名称。
  --monitor.other_metric_ids.[N]
    optional    array<string>    body    其他指标ID，ID字符串。
  --monitor.other_metric_names.[N]
    optional    array<string>    body    其他指标名称，只读。
  --new_biz.biz_id
    optional    string    body    业务ID，ID字符串。
  --new_biz.biz_info
    optional    string    body    业务对象信息。
  --new_biz.biz_type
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
  --new_biz.biz_version
    optional    integer    body    业务版本，只读。
  --new_biz.create_time
    optional    string    body    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --new_biz.id
    optional    string    body    ID信息，ID字符串。
  --new_biz.status
    optional    string    body    实体的发布状态，只读，创建和更新时无需填写。
    枚举值：
      - DRAFT: 草稿
      - PUBLISH_DEVELOPING: 发布待审核
      - PUBLISHED: 已发布
      - OFFLINE_DEVELOPING: 下线待审核
      - OFFLINE: 已下线
      - REJECT: 已驳回
  --new_biz.update_time
    optional    string    body    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --status
    optional    string    body    实体的发布状态，只读，创建和更新时无需填写。
    枚举值：
      - DRAFT: 草稿
      - PUBLISH_DEVELOPING: 发布待审核
      - PUBLISHED: 已发布
      - OFFLINE_DEVELOPING: 下线待审核
      - OFFLINE: 已下线
      - REJECT: 已驳回
  --summary_table_id
    optional    string    body    汇总表ID，只读，ID字符串。
  --time_condition_id
    optional    string    body    时间限定ID，ID字符串。
  --time_condition_name
    optional    string    body    时间限定名称，只读。
  --time_field_id
    optional    string    body    时间限定关联字段ID，ID字符串。
  --time_field_name
    optional    string    body    时间限定关联字段名称，只读。
  --update_time
    optional    string    body    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsStudio UpdateDesignDerivativeIndex --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio UpdateDesignDerivativeIndex --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "approval_info": {
      "approval_status": "DEVELOPING",
      "approval_time": "2021-08-09T10:45:53+08:00",
      "approval_type": "PUBLISH",
      "approver": "user_abc",
      "biz_id": "767881541136298009",
      "biz_info": "{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1622188710000,\"l3Id\":\"767858832775983104\",\"l2Id\":\"767858832750817280\",\"alias\":null,\"extendInfo\":\"{\\\"columnTag\\\":\\\" \\\",\\\"tableTag\\\":\\\" \\\",\\\"dirtyOutDatabase\\\":\\\"\\\",\\\"dirtyOutPrefix\\\":\\\"\\\",\\\"dirtyOutSuffix\\\":\\\"\\\",\\\"dirtyOutSwitch\\\":\\\"false\\\"}\",\"id\":\"767881541136298009\",\"description\":\"bnvdxcf\",\"tenantId\":\"62099355b894428e8916573ae635f1f9-workspace-81925a12ee4641f695d2f8d0112b33a4\",\"tbName\":\"dwi_taxi_trip_data\",\"tbLogicName\":\"标准出行数据\",\"owner\":\"CLOUDBU_TIXA_DATA\",\"queueName\":\"default\",\"schema\":\"\",\"dbName\":\"autotest\",\"distribute\":null,\"distributeColumn\":null,\"dwId\":\"8a94804c753782fb017540fdd3d1001a\",\"dwName\":\"dli\",\"dwType\":\"DLI\",\"physicalTable\":\"CREATE_SUCCESS\",\"technicalAsset\":\"UPDATE_SUCCESS\",\"businessAsset\":\"UPDATE_SUCCESS\",\"metaDataLink\":\"UPDATE_SUCCESS\",\"dataQuality\":\"UPDATE_SUCCESS\",\"dlfTask\":\"NO_NEED\",\"summaryStatus\":\"SUMMARY_SUCCESS\",\"publishToDlm\":null,\"apiId\":null,\"tbLogicGuid\":\"5fb37308-40b7-413c-9ee9-8cc5836d5762\",\"tbGuid\":\"461539cc-9e0c-43e0-ae03-947f2b325d4a\",\"tbId\":\"NativeTable-8a94804c753782fb017540fdd3d1001a-autotest-dwi_taxi_trip_data\",\"partitionConf\":\"\",\"qualityOwner\":null,\"qualityId\":\"791335443617796097\",\"useRecentlyPartition\":false,\"reversed\":null,\"dirtyOutSwitch\":false,\"dirtyOutDatabase\":\"\",\"dirtyOutPrefix\":\"\",\"dirtyOutSuffix\":\"\",\"dlfTaskId\":null,\"selfDefinedFields\":null,\"scheduleTime\":null,\"modelId\":\"767857927888449536\",\"parentTableId\":null,\"parentTableName\":null,\"parentTableCode\":null,\"logicTbName\":\"标准出行数据\",\"logicTbGuid\":\"5fb37308-40b7-413c-9ee9-8cc5836d5762\",\"logicTbId\":null,\"bizCatalogId\":\"767858832775983104\",\"bizCatalogGuid\":null,\"catalogPath\":\"{\\\"l1Id\\\":\\\"767858832738234368\\\",\\\"l2Id\\\":\\\"767858832750817280\\\",\\\"l3Id\\\":\\\"767858832775983104\\\",\\\"l4Id\\\":\\\"\\\",\\\"l5Id\\\":\\\"\\\",\\\"l6Id\\\":\\\"\\\",\\\"l7Id\\\":\\\"\\\"}\",\"secretType\":\"PUBLIC\",\"tableType\":\"MANAGED\",\"dataFormat\":\"Parquet\",\"configs\":\"{}\",\"obsBucket\":null,\"obsLocation\":null,\"approval\":null,\"tags\":[],\"attributes\":[{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541136297993\",\"nameEn\":\"vendor_id\",\"nameCh\":\"供应商编号\",\"description\":null,\"obsLocation\":\"供应商编号\",\"dataType\":\"BIGINT\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":1,\"tableModelId\":null,\"standRowId\":\"767881011295039488\",\"standRowName\":\"供应商\",\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541136298028\",\"nameEn\":\"tpep_pickup_datetime\",\"nameCh\":\"上车时间\",\"description\":null,\"obsLocation\":\"上车时间\",\"dataType\":\"TIMESTAMP\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":2,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"DATETIME\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541136298063\",\"nameEn\":\"tpep_dropoff_datetime\",\"nameCh\":\"下车时间\",\"description\":null,\"obsLocation\":\"下车时间\",\"dataType\":\"TIMESTAMP\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":3,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"DATETIME\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541136298098\",\"nameEn\":\"passenger_count\",\"nameCh\":\"乘客人数\",\"description\":null,\"obsLocation\":\"乘客人数\",\"dataType\":\"STRING\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":4,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"STRING\",\"qualityInfos\":[{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"ei_dlf_l00341563\",\"updateBy\":\"ei_dlf_l00341563\",\"createTime\":1622274591202,\"updateTime\":1622274591202,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"846326339438075904\",\"tableId\":\"767881541136298009\",\"attrId\":\"767881541136298098\",\"bizType\":\"TABLE_MODEL_ATTRIBUTE\",\"tenantId\":null,\"dataQualityId\":\"5\",\"dataQualityName\":\"字段空值\",\"alertConf\":\"${3}\u003e0.5\",\"resultDescription\":\"空值行数 : ${1}, 总行数 : ${2}, 空值率 : ${3}\",\"extendInfo\":null,\"codeTableInfo\":null,\"expression\":null,\"fromStandard\":null,\"showControl\":0,\"nameEn\":\"字段空值\",\"nameCh\":\"字段空值\",\"status\":null,\"lastL2Id\":null}],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541140492318\",\"nameEn\":\"trip_distance\",\"nameCh\":\"行驶距离\",\"description\":null,\"obsLocation\":\"行驶距离\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":5,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541140492353\",\"nameEn\":\"rate_code_id\",\"nameCh\":\"费率代码\",\"description\":null,\"obsLocation\":\"费率代码\",\"dataType\":\"BIGINT\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":6,\"tableModelId\":null,\"standRowId\":\"767881010837860352\",\"standRowName\":\"费率代码\",\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541140492388\",\"nameEn\":\"store_fwd_flag\",\"nameCh\":\"存储转发标识\",\"description\":null,\"obsLocation\":\"存储转发标识\",\"dataType\":\"STRING\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":7,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"STRING\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541140492423\",\"nameEn\":\"pu_location_id\",\"nameCh\":\"上车地点\",\"description\":null,\"obsLocation\":\"上车地点\",\"dataType\":\"STRING\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":8,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"STRING\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541144686621\",\"nameEn\":\"do_location_id\",\"nameCh\":\"下车地点\",\"description\":null,\"obsLocation\":\"下车地点\",\"dataType\":\"STRING\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":9,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"STRING\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541144686656\",\"nameEn\":\"payment_type\",\"nameCh\":\"付款方式代码\",\"description\":null,\"obsLocation\":\"付款方式代码\",\"dataType\":\"BIGINT\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":10,\"tableModelId\":null,\"standRowId\":\"767881011072741376\",\"standRowName\":\"付款方式\",\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541144686691\",\"nameEn\":\"fare_amount\",\"nameCh\":\"车费\",\"description\":null,\"obsLocation\":\"车费\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":11,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541144686726\",\"nameEn\":\"extra\",\"nameCh\":\"加收\",\"description\":null,\"obsLocation\":\"加收\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":12,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541148880926\",\"nameEn\":\"mta_tax\",\"nameCh\":\"MTA税\",\"description\":null,\"obsLocation\":\"MTA税\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":13,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541148880961\",\"nameEn\":\"tip_amount\",\"nameCh\":\"手续费\",\"description\":null,\"obsLocation\":\"手续费\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":14,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541148880996\",\"nameEn\":\"tolls_amount\",\"nameCh\":\"通行费\",\"description\":null,\"obsLocation\":\"通行费\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":15,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541148881031\",\"nameEn\":\"improvement_surcharge\",\"nameCh\":\"改善附加费\",\"description\":null,\"obsLocation\":\"改善附加费\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":16,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541153075209\",\"nameEn\":\"total_amount\",\"nameCh\":\"总车费\",\"description\":null,\"obsLocation\":\"总车费\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":17,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null}],\"relations\":[],\"reverseRelations\":[],\"mappings\":null,\"isPartition\":false,\"partition\":false,\"nameEn\":\"dwi_taxi_trip_data\",\"nameCh\":\"标准出行数据\",\"tagList\":[],\"lastL2Id\":\"767858832750817280\"}",
      "biz_info_obj": "value",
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
    "atomic_index": {
      "approval_info": {
        "approval_status": "DEVELOPING",
        "approval_time": "2021-08-09T10:45:53+08:00",
        "approval_type": "PUBLISH",
        "approver": "user_abc",
        "biz_id": "767881541136298009",
        "biz_info": "{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1622188710000,\"l3Id\":\"767858832775983104\",\"l2Id\":\"767858832750817280\",\"alias\":null,\"extendInfo\":\"{\\\"columnTag\\\":\\\" \\\",\\\"tableTag\\\":\\\" \\\",\\\"dirtyOutDatabase\\\":\\\"\\\",\\\"dirtyOutPrefix\\\":\\\"\\\",\\\"dirtyOutSuffix\\\":\\\"\\\",\\\"dirtyOutSwitch\\\":\\\"false\\\"}\",\"id\":\"767881541136298009\",\"description\":\"bnvdxcf\",\"tenantId\":\"62099355b894428e8916573ae635f1f9-workspace-81925a12ee4641f695d2f8d0112b33a4\",\"tbName\":\"dwi_taxi_trip_data\",\"tbLogicName\":\"标准出行数据\",\"owner\":\"CLOUDBU_TIXA_DATA\",\"queueName\":\"default\",\"schema\":\"\",\"dbName\":\"autotest\",\"distribute\":null,\"distributeColumn\":null,\"dwId\":\"8a94804c753782fb017540fdd3d1001a\",\"dwName\":\"dli\",\"dwType\":\"DLI\",\"physicalTable\":\"CREATE_SUCCESS\",\"technicalAsset\":\"UPDATE_SUCCESS\",\"businessAsset\":\"UPDATE_SUCCESS\",\"metaDataLink\":\"UPDATE_SUCCESS\",\"dataQuality\":\"UPDATE_SUCCESS\",\"dlfTask\":\"NO_NEED\",\"summaryStatus\":\"SUMMARY_SUCCESS\",\"publishToDlm\":null,\"apiId\":null,\"tbLogicGuid\":\"5fb37308-40b7-413c-9ee9-8cc5836d5762\",\"tbGuid\":\"461539cc-9e0c-43e0-ae03-947f2b325d4a\",\"tbId\":\"NativeTable-8a94804c753782fb017540fdd3d1001a-autotest-dwi_taxi_trip_data\",\"partitionConf\":\"\",\"qualityOwner\":null,\"qualityId\":\"791335443617796097\",\"useRecentlyPartition\":false,\"reversed\":null,\"dirtyOutSwitch\":false,\"dirtyOutDatabase\":\"\",\"dirtyOutPrefix\":\"\",\"dirtyOutSuffix\":\"\",\"dlfTaskId\":null,\"selfDefinedFields\":null,\"scheduleTime\":null,\"modelId\":\"767857927888449536\",\"parentTableId\":null,\"parentTableName\":null,\"parentTableCode\":null,\"logicTbName\":\"标准出行数据\",\"logicTbGuid\":\"5fb37308-40b7-413c-9ee9-8cc5836d5762\",\"logicTbId\":null,\"bizCatalogId\":\"767858832775983104\",\"bizCatalogGuid\":null,\"catalogPath\":\"{\\\"l1Id\\\":\\\"767858832738234368\\\",\\\"l2Id\\\":\\\"767858832750817280\\\",\\\"l3Id\\\":\\\"767858832775983104\\\",\\\"l4Id\\\":\\\"\\\",\\\"l5Id\\\":\\\"\\\",\\\"l6Id\\\":\\\"\\\",\\\"l7Id\\\":\\\"\\\"}\",\"secretType\":\"PUBLIC\",\"tableType\":\"MANAGED\",\"dataFormat\":\"Parquet\",\"configs\":\"{}\",\"obsBucket\":null,\"obsLocation\":null,\"approval\":null,\"tags\":[],\"attributes\":[{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541136297993\",\"nameEn\":\"vendor_id\",\"nameCh\":\"供应商编号\",\"description\":null,\"obsLocation\":\"供应商编号\",\"dataType\":\"BIGINT\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":1,\"tableModelId\":null,\"standRowId\":\"767881011295039488\",\"standRowName\":\"供应商\",\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541136298028\",\"nameEn\":\"tpep_pickup_datetime\",\"nameCh\":\"上车时间\",\"description\":null,\"obsLocation\":\"上车时间\",\"dataType\":\"TIMESTAMP\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":2,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"DATETIME\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541136298063\",\"nameEn\":\"tpep_dropoff_datetime\",\"nameCh\":\"下车时间\",\"description\":null,\"obsLocation\":\"下车时间\",\"dataType\":\"TIMESTAMP\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":3,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"DATETIME\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541136298098\",\"nameEn\":\"passenger_count\",\"nameCh\":\"乘客人数\",\"description\":null,\"obsLocation\":\"乘客人数\",\"dataType\":\"STRING\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":4,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"STRING\",\"qualityInfos\":[{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"ei_dlf_l00341563\",\"updateBy\":\"ei_dlf_l00341563\",\"createTime\":1622274591202,\"updateTime\":1622274591202,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"846326339438075904\",\"tableId\":\"767881541136298009\",\"attrId\":\"767881541136298098\",\"bizType\":\"TABLE_MODEL_ATTRIBUTE\",\"tenantId\":null,\"dataQualityId\":\"5\",\"dataQualityName\":\"字段空值\",\"alertConf\":\"${3}\u003e0.5\",\"resultDescription\":\"空值行数 : ${1}, 总行数 : ${2}, 空值率 : ${3}\",\"extendInfo\":null,\"codeTableInfo\":null,\"expression\":null,\"fromStandard\":null,\"showControl\":0,\"nameEn\":\"字段空值\",\"nameCh\":\"字段空值\",\"status\":null,\"lastL2Id\":null}],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541140492318\",\"nameEn\":\"trip_distance\",\"nameCh\":\"行驶距离\",\"description\":null,\"obsLocation\":\"行驶距离\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":5,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541140492353\",\"nameEn\":\"rate_code_id\",\"nameCh\":\"费率代码\",\"description\":null,\"obsLocation\":\"费率代码\",\"dataType\":\"BIGINT\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":6,\"tableModelId\":null,\"standRowId\":\"767881010837860352\",\"standRowName\":\"费率代码\",\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541140492388\",\"nameEn\":\"store_fwd_flag\",\"nameCh\":\"存储转发标识\",\"description\":null,\"obsLocation\":\"存储转发标识\",\"dataType\":\"STRING\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":7,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"STRING\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541140492423\",\"nameEn\":\"pu_location_id\",\"nameCh\":\"上车地点\",\"description\":null,\"obsLocation\":\"上车地点\",\"dataType\":\"STRING\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":8,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"STRING\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541144686621\",\"nameEn\":\"do_location_id\",\"nameCh\":\"下车地点\",\"description\":null,\"obsLocation\":\"下车地点\",\"dataType\":\"STRING\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":9,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"STRING\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541144686656\",\"nameEn\":\"payment_type\",\"nameCh\":\"付款方式代码\",\"description\":null,\"obsLocation\":\"付款方式代码\",\"dataType\":\"BIGINT\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":10,\"tableModelId\":null,\"standRowId\":\"767881011072741376\",\"standRowName\":\"付款方式\",\"tags\":[],\"dataTypeExtend\":\"\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541144686691\",\"nameEn\":\"fare_amount\",\"nameCh\":\"车费\",\"description\":null,\"obsLocation\":\"车费\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":11,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541144686726\",\"nameEn\":\"extra\",\"nameCh\":\"加收\",\"description\":null,\"obsLocation\":\"加收\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":12,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541148880926\",\"nameEn\":\"mta_tax\",\"nameCh\":\"MTA税\",\"description\":null,\"obsLocation\":\"MTA税\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":13,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541148880961\",\"nameEn\":\"tip_amount\",\"nameCh\":\"手续费\",\"description\":null,\"obsLocation\":\"手续费\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":14,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541148880996\",\"nameEn\":\"tolls_amount\",\"nameCh\":\"通行费\",\"description\":null,\"obsLocation\":\"通行费\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":15,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541148881031\",\"nameEn\":\"improvement_surcharge\",\"nameCh\":\"改善附加费\",\"description\":null,\"obsLocation\":\"改善附加费\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":16,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null},{\"versionName\":null,\"versionTag\":null,\"versionId\":null,\"createBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"updateBy\":\"7b71e498e75d44048c9a22dd3c54f978\",\"createTime\":1603118826000,\"updateTime\":1608690849000,\"l3Id\":null,\"l2Id\":null,\"alias\":null,\"id\":\"767881541153075209\",\"nameEn\":\"total_amount\",\"nameCh\":\"总车费\",\"description\":null,\"obsLocation\":\"总车费\",\"dataType\":\"DECIMAL\",\"isPrimaryKey\":false,\"isPartitionKey\":false,\"isForeignKey\":false,\"extendField\":false,\"ordinal\":17,\"tableModelId\":null,\"standRowId\":null,\"standRowName\":null,\"tags\":[],\"dataTypeExtend\":\"(10,2)\",\"domainType\":\"NUMBER\",\"qualityInfos\":[],\"standElementValues\":null,\"notNull\":true,\"tenantId\":null,\"partitionKey\":false,\"foreignKey\":false,\"primaryKey\":false,\"status\":null,\"lastL2Id\":null}],\"relations\":[],\"reverseRelations\":[],\"mappings\":null,\"isPartition\":false,\"partition\":false,\"nameEn\":\"dwi_taxi_trip_data\",\"nameCh\":\"标准出行数据\",\"tagList\":[],\"lastL2Id\":\"767858832750817280\"}",
        "biz_info_obj": "value",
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
      "biz_type": "TABLE_MODE",
      "cal_exp": "string",
      "cal_fn_ids": [
        {}
      ],
      "create_by": "string",
      "create_time": "string",
      "description": "string",
      "dw_type": "MRS_HIVE",
      "field_ids": [
        {}
      ],
      "field_names": [
        {}
      ],
      "id": "string",
      "l1": "城市交通",
      "l1_id": "string",
      "l2": "行程记录",
      "l2_id": "873232716601204736",
      "l3": "标准记录",
      "l3_id": "string",
      "name_ch": "string",
      "name_en": "string",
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
      "status": "PUBLISHED",
      "table_id": "string",
      "tb_name": "string",
      "update_time": "string"
    },
    "atomic_index_id": "string",
    "common_conditions": [
      {
        "cal_exp": "string",
        "cal_fn_ids": [
          {}
        ],
        "field_ids": [
          {}
        ],
        "field_names": [
          {}
        ],
        "front_configs": "string",
        "id": "string",
        "name": "string"
      }
    ],
    "create_by": "string",
    "create_time": "string",
    "data_type": "string",
    "description": "string",
    "dimension_groups": [
      {
        "biz_type": "TABLE_MODE",
        "dimension_id": "string",
        "dw_type": "string",
        "group_code": "string",
        "group_id": "string",
        "group_name": "string",
        "hierarchies": [
          {
            "attrs": [
              {
                "attr": {
                  "alias": "string",
                  "code_table_field_id": "string",
                  "create_by": "string",
                  "create_time": "string",
                  "data_type": "string",
                  "data_type_extend": "string",
                  "description": "string",
                  "dimension_id": "string",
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
                  "stand_row_name": "string",
                  "status": "PUBLISHED",
                  "update_time": "string"
                },
                "attr_id": "string",
                "attr_name_ch": "string",
                "attr_name_en": "string",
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
                    "alias": "string",
                    "code_table_field_id": "string",
                    "create_by": "string",
                    "create_time": "string",
                    "data_type": "string",
                    "data_type_extend": "string",
                    "description": "string",
                    "dimension_id": "string",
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
                    "stand_row_name": "string",
                    "status": "PUBLISHED",
                    "update_time": "string"
                  }
                ],
                "hierarchies_id": "string",
                "id": "string",
                "level": 0
              }
            ],
            "create_by": "string",
            "create_time": "string",
            "id": "string",
            "name": "string",
            "update_by": "string",
            "update_time": "string"
          }
        ],
        "hierarchies_id": "string",
        "id": "string",
        "l1": "城市交通",
        "l1_id": "string",
        "l2": "行程记录",
        "l2_id": "873232716601204736",
        "l3": "标准记录",
        "l3_id": "string",
        "ordinal": 0,
        "role": "string"
      }
    ],
    "id": "string",
    "l1": "城市交通",
    "l1_id": "string",
    "l2": "行程记录",
    "l2_id": "873232716601204736",
    "l3": "标准记录",
    "l3_id": "string",
    "monitor": {
      "expression": "string",
      "front_configs": "string",
      "id": "string",
      "metric_id": "string",
      "metric_type": "TABLE_MODE",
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
    "name_ch": "string",
    "name_en": "string",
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
    "status": "PUBLISHED",
    "summary_table_id": "string",
    "time_condition_id": "string",
    "time_condition_name": "string",
    "time_field_id": "string",
    "time_field_name": "string",
    "update_time": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsStudio UpdateDesignDerivativeIndex --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.value.id
    string    编码，ID字符串。
  data.value.name_en
    string    字段名。
  data.value.name_ch
    string    中文名。
  data.value.description
    string    描述，只读。
  data.value.create_by
    string    创建人。
  data.value.data_type
    string    字段类型。
  data.value.l1_id
    string    主题域分组ID，只读，ID字符串。
  data.value.l2_id
    string    主题域ID，只读，创建和更新时无需填写。
  data.value.l3_id
    string    业务对象guid，ID字符串。
  data.value.status
    string    实体的发布状态，只读，创建和更新时无需填写。
    枚举值：
      - DRAFT: 草稿
      - PUBLISH_DEVELOPING: 发布待审核
      - PUBLISHED: 已发布
      - OFFLINE_DEVELOPING: 下线待审核
      - OFFLINE: 已下线
      - REJECT: 已驳回
  data.value.atomic_index_id
    string    原子指标ID，ID字符串。
  data.value.time_condition_id
    string    时间限定ID，ID字符串。
  data.value.time_field_id
    string    时间限定关联字段ID，ID字符串。
  data.value.time_field_name
    string    时间限定关联字段名称，只读。
  data.value.common_conditions.[N].name
    string    名称。
  data.value.common_conditions.[N].field_ids.[N]
    array<string>    字段id信息，格式：table_id.field_id。
  data.value.common_conditions.[N].field_names.[N]
    array<string>    字段名称信息，格式：表名称.字段名称。
  data.value.common_conditions.[N].cal_exp
    string    计算表达式，形如'${table_id.column_id} > 1'，其中table_id表示引用字段所属表ID，column_id表示引用字段ID。
  data.value.common_conditions.[N].cal_fn_ids.[N]
    array<string>    引用函数ID，ID字符串。
  data.value.common_conditions.[N].front_configs
    string    前端表达式配置，用于前端数据恢复。
  data.value.common_conditions.[N].id
    string    通用限定ID，只读，ID字符串。
  data.value.dimension_groups.[N].group_id
    string    维度分组ID。
  data.value.dimension_groups.[N].role
    string    维度角色。
  data.value.dimension_groups.[N].dimension_id
    string    维度ID，ID字符串。
  data.value.dimension_groups.[N].hierarchies_id
    string    维度层级ID，ID字符串。
  data.value.dimension_groups.[N].ordinal
    integer    序号，只读。
  data.value.dimension_groups.[N].group_name
    string    维度分组名称。
  data.value.dimension_groups.[N].group_code
    string    维度分组编码。
  data.value.dimension_groups.[N].biz_type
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
  data.value.dimension_groups.[N].hierarchies.[N].id
    string    编码，ID字符串。
  data.value.dimension_groups.[N].hierarchies.[N].name
    string    层级名称。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].id
    string    编码，ID字符串。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].hierarchies_id
    string    层级ID，ID字符串。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].attr_id
    string    属性ID，ID字符串。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].level
    integer    层次。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].attr_name_en
    string    引用属性编码。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].attr_name_ch
    string    引用属性名称，只读。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attr_ids.[N]
    array<string>    详情属性ID，ID字符串。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attr_name_ens.[N]
    array<string>    详情属性英文。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attr_name_chs.[N]
    array<string>    详情属性中文，只读。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].attr.id
    string    编码，ID字符串。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].attr.dimension_id
    string    维度ID，只读，ID字符串。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].attr.code_table_field_id
    string    码表属性ID，ID字符串。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].attr.name_en
    string    字段名。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].attr.name_ch
    string    业务属性。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].attr.description
    string    描述。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].attr.create_by
    string    创建人。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].attr.data_type
    string    字段类型。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].attr.domain_type
    string    字段类型所属域。
    枚举值：
      - NUMBER: 数字类型
      - STRING: 字符类型
      - DATETIME: 日期类型
      - BLOB: 大对象(BLOB)
      - OTHER: 其它类型
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].attr.data_type_extend
    string    数据类型扩展字段。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].attr.is_primary_key
    boolean    是否主键。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].attr.is_biz_primary
    boolean    是否业务主键。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].attr.is_partition_key
    boolean    是否分区。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].attr.ordinal
    integer    序号。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].attr.not_null
    boolean    是否不为空。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].attr.stand_row_id
    string    关联的数据标准的ID，ID字符串。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].attr.stand_row_name
    string    关联的数据标准名称，只读。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].id
    string    编码ID，ID字符串。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].table_id
    string    表ID，只读，ID字符串。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].attr_id
    string    属性ID，只读，ID字符串。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].biz_type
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
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].data_quality_id
    string    质量ID，ID字符串。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].show_control
    integer    是否要显示正则表达式。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].data_quality_name
    string    质量名称。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].alert_conf
    string    告警配置。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].expression
    string    正则相关校验规则中正则配置。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].extend_info
    string    扩展信息。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].from_standard
    boolean    是否来源于数据标准质量配置，只读。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].result_description
    string    结果说明。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].create_by
    string    创建人，只读。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].update_by
    string    更新人，只读。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].id
    string    密级ID，ID字符串。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].uuid
    string    数据安全主键。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].name
    string    密级名。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].slevel
    integer    密级等级。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].description
    string    密级描述。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].create_by
    string    创建人。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].update_by
    string    更新人。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.id
    string    ID信息，ID字符串。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.biz_type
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
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.biz_id
    string    业务ID，ID字符串。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.biz_info
    string    业务对象信息。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.status
    string    实体的发布状态，只读，创建和更新时无需填写。
    枚举值：
      - DRAFT: 草稿
      - PUBLISH_DEVELOPING: 发布待审核
      - PUBLISHED: 已发布
      - OFFLINE_DEVELOPING: 下线待审核
      - OFFLINE: 已下线
      - REJECT: 已驳回
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.biz_version
    integer    业务版本，只读。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].attr.status
    string    实体的发布状态，只读，创建和更新时无需填写。
    枚举值：
      - DRAFT: 草稿
      - PUBLISH_DEVELOPING: 发布待审核
      - PUBLISHED: 已发布
      - OFFLINE_DEVELOPING: 下线待审核
      - OFFLINE: 已下线
      - REJECT: 已驳回
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].attr.create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].attr.update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].attr.alias
    string    别名
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].attr.self_defined_fields.[N].fd_name_ch
    string    自定义项中文名。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].attr.self_defined_fields.[N].fd_name_en
    string    自定义项英文名。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].attr.self_defined_fields.[N].not_null
    boolean    是否必填。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].attr.self_defined_fields.[N].fd_value
    string    属性值。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].id
    string    编码，ID字符串。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].dimension_id
    string    维度ID，只读，ID字符串。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].code_table_field_id
    string    码表属性ID，ID字符串。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].name_en
    string    字段名。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].name_ch
    string    业务属性。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].description
    string    描述。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].create_by
    string    创建人。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].data_type
    string    字段类型。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].domain_type
    string    字段类型所属域。
    枚举值：
      - NUMBER: 数字类型
      - STRING: 字符类型
      - DATETIME: 日期类型
      - BLOB: 大对象(BLOB)
      - OTHER: 其它类型
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].data_type_extend
    string    数据类型扩展字段。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].is_primary_key
    boolean    是否主键。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].is_biz_primary
    boolean    是否业务主键。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].is_partition_key
    boolean    是否分区。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].ordinal
    integer    序号。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].not_null
    boolean    是否不为空。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].stand_row_id
    string    关联的数据标准的ID，ID字符串。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].stand_row_name
    string    关联的数据标准名称，只读。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].id
    string    编码ID，ID字符串。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].table_id
    string    表ID，只读，ID字符串。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].attr_id
    string    属性ID，只读，ID字符串。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].biz_type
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
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].data_quality_id
    string    质量ID，ID字符串。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].show_control
    integer    是否要显示正则表达式。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].data_quality_name
    string    质量名称。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].alert_conf
    string    告警配置。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].expression
    string    正则相关校验规则中正则配置。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].extend_info
    string    扩展信息。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].from_standard
    boolean    是否来源于数据标准质量配置，只读。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].result_description
    string    结果说明。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].create_by
    string    创建人，只读。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].update_by
    string    更新人，只读。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].id
    string    密级ID，ID字符串。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].uuid
    string    数据安全主键。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].name
    string    密级名。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].slevel
    integer    密级等级。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].description
    string    密级描述。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].create_by
    string    创建人。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].update_by
    string    更新人。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.id
    string    ID信息，ID字符串。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.biz_type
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
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.biz_id
    string    业务ID，ID字符串。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.biz_info
    string    业务对象信息。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.status
    string    实体的发布状态，只读，创建和更新时无需填写。
    枚举值：
      - DRAFT: 草稿
      - PUBLISH_DEVELOPING: 发布待审核
      - PUBLISHED: 已发布
      - OFFLINE_DEVELOPING: 下线待审核
      - OFFLINE: 已下线
      - REJECT: 已驳回
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.biz_version
    integer    业务版本，只读。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].status
    string    实体的发布状态，只读，创建和更新时无需填写。
    枚举值：
      - DRAFT: 草稿
      - PUBLISH_DEVELOPING: 发布待审核
      - PUBLISHED: 已发布
      - OFFLINE_DEVELOPING: 下线待审核
      - OFFLINE: 已下线
      - REJECT: 已驳回
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].alias
    string    别名
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].self_defined_fields.[N].fd_name_ch
    string    自定义项中文名。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].self_defined_fields.[N].fd_name_en
    string    自定义项英文名。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].self_defined_fields.[N].not_null
    boolean    是否必填。
  data.value.dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].self_defined_fields.[N].fd_value
    string    属性值。
  data.value.dimension_groups.[N].hierarchies.[N].create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.dimension_groups.[N].hierarchies.[N].update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.dimension_groups.[N].hierarchies.[N].create_by
    string    创建人。
  data.value.dimension_groups.[N].hierarchies.[N].update_by
    string    更新人。
  data.value.dimension_groups.[N].l1
    string    主题域分组中文名，只读，创建和更新时无需填写。
  data.value.dimension_groups.[N].l2
    string    主题域中文名，只读，创建和更新时无需填写。
  data.value.dimension_groups.[N].l3
    string    业务对象中文名，只读，创建和更新时无需填写。
  data.value.dimension_groups.[N].l1_id
    string    主题域分组ID，只读，ID字符串。
  data.value.dimension_groups.[N].l2_id
    string    主题域ID，只读，创建和更新时无需填写。
  data.value.dimension_groups.[N].l3_id
    string    业务对象ID，只读，ID字符串。
  data.value.dimension_groups.[N].dw_type
    string    数据连接类型。
  data.value.dimension_groups.[N].id
    string    层级的ID，只读，ID字符串。
  data.value.monitor.id
    string    编码，ID字符串。
  data.value.monitor.other_metric_ids.[N]
    array<string>    其他指标ID，ID字符串。
  data.value.monitor.other_metric_names.[N]
    array<string>    其他指标名称，只读。
  data.value.monitor.other_compound_metric_ids.[N]
    array<string>    其他复合指标ID，ID字符串。
  data.value.monitor.other_compound_metric_names.[N]
    array<string>    其他复合指标名称。
  data.value.monitor.expression
    string    告警表达式。
  data.value.monitor.metric_id
    string    挂载指ID，ID字符串。
  data.value.monitor.front_configs
    string    前端表达式配置，用于前端数据恢复。
  data.value.monitor.metric_type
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
  data.value.atomic_index.id
    string    编码，ID字符串。
  data.value.atomic_index.name_en
    string    原子指标英文名。
  data.value.atomic_index.name_ch
    string    原子指标英文名。
  data.value.atomic_index.description
    string    描述。
  data.value.atomic_index.create_by
    string    创建人。
  data.value.atomic_index.cal_exp
    string    计算表达式，形如'sum(${fact_column_id})'，其中fact_column_id表示引用事实表中的字段ID
  data.value.atomic_index.cal_fn_ids.[N]
    array<string>    引用函数ID，ID字符串。
  data.value.atomic_index.l1_id
    string    主题域分组ID，只读，ID字符串。
  data.value.atomic_index.l2_id
    string    主题域ID，只读，创建和更新时无需填写。
  data.value.atomic_index.l3_id
    string    业务对象guid，ID字符串。
  data.value.atomic_index.table_id
    string    事实表ID，ID字符串。
  data.value.atomic_index.tb_name
    string    事实表名称。
  data.value.atomic_index.dw_type
    string    数据连接类型，对应表所在的数仓类型，取值可以为DLI、DWS、MRS_HIVE、POSTGRESQL、MRS_SPARK、CLICKHOUSE、MYSQL、ORACLE和DORIS等。
  data.value.atomic_index.field_ids.[N]
    array<string>    字段ID信息，ID字符串。
  data.value.atomic_index.field_names.[N]
    array<string>    字段名称信息。
  data.value.atomic_index.status
    string    实体的发布状态，只读，创建和更新时无需填写。
    枚举值：
      - DRAFT: 草稿
      - PUBLISH_DEVELOPING: 发布待审核
      - PUBLISHED: 已发布
      - OFFLINE_DEVELOPING: 下线待审核
      - OFFLINE: 已下线
      - REJECT: 已驳回
  data.value.atomic_index.biz_type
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
  data.value.atomic_index.create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.atomic_index.update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.atomic_index.l1
    string    主题域分组中文名，只读，创建和更新时无需填写。
  data.value.atomic_index.l2
    string    主题域中文名，只读，创建和更新时无需填写。
  data.value.atomic_index.l3
    string    业务对象中文名，只读，创建和更新时无需填写。
  data.value.atomic_index.approval_info.id
    string    审批单ID，ID字符串。
  data.value.atomic_index.approval_info.tenant_id
    string    项目ID，获取方式参考接口路径参数“project_id”。
  data.value.atomic_index.approval_info.name_ch
    string    业务中文名。
  data.value.atomic_index.approval_info.name_en
    string    业务英文名。
  data.value.atomic_index.approval_info.biz_id
    string    业务ID，ID字符串。
  data.value.atomic_index.approval_info.biz_type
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
  data.value.atomic_index.approval_info.biz_info
    string    序列化之后的业务详情，类型是string。
  data.value.atomic_index.approval_info.biz_info_obj
    object    业务详情，类型是object。
  data.value.atomic_index.approval_info.biz_version
    integer    业务版本。
  data.value.atomic_index.approval_info.biz_status
    string    实体的发布状态，只读，创建和更新时无需填写。
    枚举值：
      - DRAFT: 草稿
      - PUBLISH_DEVELOPING: 发布待审核
      - PUBLISHED: 已发布
      - OFFLINE_DEVELOPING: 下线待审核
      - OFFLINE: 已下线
      - REJECT: 已驳回
  data.value.atomic_index.approval_info.approval_status
    string    业务审批状态，只读。
    枚举值：
      - DEVELOPING: 审核中
      - APPROVED: 审核通过
      - REJECT: 审核驳回
      - WITHDREW: 审核撤销
  data.value.atomic_index.approval_info.approval_type
    string    业务审核类型。
    枚举值：
      - PUBLISH: 发布
      - OFFLINE: 下线
  data.value.atomic_index.approval_info.submit_time
    string    提交时间。
  data.value.atomic_index.approval_info.create_by
    string    创建者。
  data.value.atomic_index.approval_info.l1
    string    主题域分组中文名，只读，创建和更新时无需填写。
  data.value.atomic_index.approval_info.l2
    string    主题域中文名，只读，创建和更新时无需填写。
  data.value.atomic_index.approval_info.l3
    string    业务对象中文名，只读，创建和更新时无需填写。
  data.value.atomic_index.approval_info.approval_time
    string    审核时间。
  data.value.atomic_index.approval_info.approver
    string    审核人。
  data.value.atomic_index.approval_info.email
    string    审核人邮箱。
  data.value.atomic_index.approval_info.msg
    string    审核信息。
  data.value.atomic_index.approval_info.directory_path
    string    目录树。
  data.value.atomic_index.new_biz.id
    string    ID信息，ID字符串。
  data.value.atomic_index.new_biz.biz_type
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
  data.value.atomic_index.new_biz.biz_id
    string    业务ID，ID字符串。
  data.value.atomic_index.new_biz.biz_info
    string    业务对象信息。
  data.value.atomic_index.new_biz.status
    string    实体的发布状态，只读，创建和更新时无需填写。
    枚举值：
      - DRAFT: 草稿
      - PUBLISH_DEVELOPING: 发布待审核
      - PUBLISHED: 已发布
      - OFFLINE_DEVELOPING: 下线待审核
      - OFFLINE: 已下线
      - REJECT: 已驳回
  data.value.atomic_index.new_biz.biz_version
    integer    业务版本，只读。
  data.value.atomic_index.new_biz.create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.atomic_index.new_biz.update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.time_condition_name
    string    时间限定名称，只读。
  data.value.create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.l1
    string    主题域分组中文名，只读，创建和更新时无需填写。
  data.value.l2
    string    主题域中文名，只读，创建和更新时无需填写。
  data.value.l3
    string    业务对象中文名，只读，创建和更新时无需填写。
  data.value.summary_table_id
    string    汇总表ID，只读，ID字符串。
  data.value.approval_info.id
    string    审批单ID，ID字符串。
  data.value.approval_info.tenant_id
    string    项目ID，获取方式参考接口路径参数“project_id”。
  data.value.approval_info.name_ch
    string    业务中文名。
  data.value.approval_info.name_en
    string    业务英文名。
  data.value.approval_info.biz_id
    string    业务ID，ID字符串。
  data.value.approval_info.biz_type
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
  data.value.approval_info.biz_info
    string    序列化之后的业务详情，类型是string。
  data.value.approval_info.biz_info_obj
    object    业务详情，类型是object。
  data.value.approval_info.biz_version
    integer    业务版本。
  data.value.approval_info.biz_status
    string    实体的发布状态，只读，创建和更新时无需填写。
    枚举值：
      - DRAFT: 草稿
      - PUBLISH_DEVELOPING: 发布待审核
      - PUBLISHED: 已发布
      - OFFLINE_DEVELOPING: 下线待审核
      - OFFLINE: 已下线
      - REJECT: 已驳回
  data.value.approval_info.approval_status
    string    业务审批状态，只读。
    枚举值：
      - DEVELOPING: 审核中
      - APPROVED: 审核通过
      - REJECT: 审核驳回
      - WITHDREW: 审核撤销
  data.value.approval_info.approval_type
    string    业务审核类型。
    枚举值：
      - PUBLISH: 发布
      - OFFLINE: 下线
  data.value.approval_info.submit_time
    string    提交时间。
  data.value.approval_info.create_by
    string    创建者。
  data.value.approval_info.l1
    string    主题域分组中文名，只读，创建和更新时无需填写。
  data.value.approval_info.l2
    string    主题域中文名，只读，创建和更新时无需填写。
  data.value.approval_info.l3
    string    业务对象中文名，只读，创建和更新时无需填写。
  data.value.approval_info.approval_time
    string    审核时间。
  data.value.approval_info.approver
    string    审核人。
  data.value.approval_info.email
    string    审核人邮箱。
  data.value.approval_info.msg
    string    审核信息。
  data.value.approval_info.directory_path
    string    目录树。
  data.value.new_biz.id
    string    ID信息，ID字符串。
  data.value.new_biz.biz_type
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
  data.value.new_biz.biz_id
    string    业务ID，ID字符串。
  data.value.new_biz.biz_info
    string    业务对象信息。
  data.value.new_biz.status
    string    实体的发布状态，只读，创建和更新时无需填写。
    枚举值：
      - DRAFT: 草稿
      - PUBLISH_DEVELOPING: 发布待审核
      - PUBLISHED: 已发布
      - OFFLINE_DEVELOPING: 下线待审核
      - OFFLINE: 已下线
      - REJECT: 已驳回
  data.value.new_biz.biz_version
    integer    业务版本，只读。
  data.value.new_biz.create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.new_biz.update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "value": {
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
      "atomic_index": {
        "approval_info": {
          "approval_status": "APPROVED",
          "approval_time": "2021-08-06T18:02:59+08:00",
          "approval_type": null,
          "approver": "abc",
          "biz_id": "873264909264257024",
          "biz_info": null,
          "biz_info_obj": null,
          "biz_status": "PUBLISHED",
          "biz_type": null,
          "biz_version": 0,
          "create_by": null,
          "directory_path": null,
          "email": null,
          "id": "873264909926957056",
          "l1": null,
          "l2": null,
          "l3": null,
          "msg": "Fast Approval OK.",
          "name_ch": null,
          "name_en": null,
          "submit_time": "2021-08-06T18:02:59+08:00",
          "tenant_id": null
        },
        "biz_type": "FACT_LOGIC_TABLE",
        "cal_exp": "sum(${873264563087376397})",
        "cal_fn_ids": null,
        "create_by": "abc",
        "create_time": "2021-08-06T18:02:59+08:00",
        "description": "",
        "dw_type": "DLI",
        "field_ids": [
          "873264563087376397"
        ],
        "field_names": null,
        "id": "873264909264257024",
        "l1": "城市交通",
        "l1_id": "873232498044411904",
        "l2": "行程记录",
        "l2_id": "873232716601204736",
        "l3": "行程事实",
        "l3_id": "873233440420560896",
        "name_ch": "总车费",
        "name_en": "sum_total_amount",
        "new_biz": null,
        "status": "PUBLISHED",
        "table_id": "873264563070599168",
        "tb_name": "行程订单",
        "update_time": "2021-08-06T18:02:59+08:00"
      },
      "atomic_index_id": "string",
      "common_conditions": [
        {
          "cal_exp": "string",
          "cal_fn_ids": [
            "string"
          ],
          "field_ids": [
            "string"
          ],
          "field_names": [
            "string"
          ],
          "front_configs": "string",
          "id": "string",
          "name": "string"
        }
      ],
      "create_by": "string",
      "create_time": "string",
      "data_type": "string",
      "description": "string",
      "dimension_groups": [
        {
          "biz_type": "TABLE_MODE",
          "dimension_id": "string",
          "dw_type": "string",
          "group_code": "string",
          "group_id": "string",
          "group_name": "string",
          "hierarchies": [
            {
              "attrs": [
                {
                  "attr": {
                    "alias": "string",
                    "code_table_field_id": "string",
                    "create_by": "string",
                    "create_time": "string",
                    "data_type": "string",
                    "data_type_extend": "string",
                    "description": "string",
                    "dimension_id": "string",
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
                    "stand_row_name": "string",
                    "status": "PUBLISHED",
                    "update_time": "string"
                  },
                  "attr_id": "string",
                  "attr_name_ch": "string",
                  "attr_name_en": "string",
                  "detail_attr_ids": [
                    "string"
                  ],
                  "detail_attr_name_chs": [
                    "string"
                  ],
                  "detail_attr_name_ens": [
                    "string"
                  ],
                  "detail_attrs": [
                    {
                      "alias": "string",
                      "code_table_field_id": "string",
                      "create_by": "string",
                      "create_time": "string",
                      "data_type": "string",
                      "data_type_extend": "string",
                      "description": "string",
                      "dimension_id": "string",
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
                      "stand_row_name": "string",
                      "status": "PUBLISHED",
                      "update_time": "string"
                    }
                  ],
                  "hierarchies_id": "string",
                  "id": "string",
                  "level": 0
                }
              ],
              "create_by": "string",
              "create_time": "string",
              "id": "string",
              "name": "string",
              "update_by": "string",
              "update_time": "string"
            }
          ],
          "hierarchies_id": "string",
          "id": "string",
          "l1": "城市交通",
          "l1_id": "string",
          "l2": "行程记录",
          "l2_id": "873232716601204736",
          "l3": "标准记录",
          "l3_id": "string",
          "ordinal": 0,
          "role": "string"
        }
      ],
      "id": "string",
      "l1": "城市交通",
      "l1_id": "string",
      "l2": "行程记录",
      "l2_id": "873232716601204736",
      "l3": "标准记录",
      "l3_id": "string",
      "monitor": {
        "expression": "string",
        "front_configs": "string",
        "id": "string",
        "metric_id": "string",
        "metric_type": "TABLE_MODE",
        "other_compound_metric_ids": [
          "string"
        ],
        "other_compound_metric_names": [
          "string"
        ],
        "other_metric_ids": [
          "string"
        ],
        "other_metric_names": [
          "string"
        ]
      },
      "name_ch": "string",
      "name_en": "string",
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
      "status": "PUBLISHED",
      "summary_table_id": "string",
      "time_condition_id": "string",
      "time_condition_name": "string",
      "time_field_id": "string",
      "time_field_name": "string",
      "update_time": "string"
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
