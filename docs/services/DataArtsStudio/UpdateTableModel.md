# UpdateTableModel

在关系建模中更新一个表模型及其属性，包括逻辑实体和物理表。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`PUT /v2/{{project_id}}/design/table-model`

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
  --attributes.[N].data_type
    required    string    body    字段类型。
  --attributes.[N].is_primary_key
    required    boolean    body    是否主键。
  --attributes.[N].name_ch
    required    string    body    业务属性。
  --attributes.[N].name_en
    required    string    body    字段名。
  --description
    required    string    body    描述。
  --dw_type
    required    string    body    数据连接类型，对应表所在的数仓类型，取值可以为DLI、DWS、MRS_HIVE、POSTGRESQL、MRS_SPARK、CLICKHOUSE、MYSQL、ORACLE和DORIS等。
  --id
    required    string    body    编码，ID字符串。
  --logic_tb_name
    required    string    body    逻辑实体名。
  --model_id
    required    string    body    所属关系建模的模型ID，ID字符串。
  --tb_name
    required    string    body    表名。
  --alias
    optional    string    body    别名。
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
  --attributes.[N].alias
    optional    string    body    别名。
  --attributes.[N].code
    optional    string    body    逻辑属性编码
  --attributes.[N].create_by
    optional    string    body    创建人。
  --attributes.[N].create_time
    optional    string    body    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --attributes.[N].data_type_extend
    optional    string    body    数据类型扩展字段。
  --attributes.[N].description
    optional    string    body    描述。
  --attributes.[N].domain_type
    optional    string    body    字段类型所属域。
    枚举值：
      - NUMBER: 数字类型
      - STRING: 字符类型
      - DATETIME: 日期类型
      - BLOB: 大对象(BLOB)
      - OTHER: 其它类型
  --attributes.[N].extend_field
    optional    boolean    body    是否继承的属性。
  --attributes.[N].id
    optional    string    body    编码，ID字符串。
  --attributes.[N].is_foreign_key
    optional    boolean    body    是否外键。
  --attributes.[N].is_partition_key
    optional    boolean    body    是否分区键。
  --attributes.[N].not_null
    optional    boolean    body    是否不为空。
  --attributes.[N].obs_location
    optional    string    body    obs路径，子路径。
  --attributes.[N].ordinal
    optional    integer    body    序号。
  --attributes.[N].quality_infos.[N].alert_conf
    optional    string    body    告警配置。
  --attributes.[N].quality_infos.[N].attr_id
    optional    string    body    属性ID，只读，ID字符串。
  --attributes.[N].quality_infos.[N].biz_type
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
  --attributes.[N].quality_infos.[N].create_by
    optional    string    body    创建人，只读。
  --attributes.[N].quality_infos.[N].create_time
    optional    string    body    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --attributes.[N].quality_infos.[N].data_quality_id
    optional    string    body    质量ID，ID字符串。
  --attributes.[N].quality_infos.[N].data_quality_name
    optional    string    body    质量名称。
  --attributes.[N].quality_infos.[N].expression
    optional    string    body    正则相关校验规则中正则配置。
  --attributes.[N].quality_infos.[N].extend_info
    optional    string    body    扩展信息。
  --attributes.[N].quality_infos.[N].from_standard
    optional    boolean    body    是否来源于数据标准质量配置，只读。
  --attributes.[N].quality_infos.[N].id
    optional    string    body    编码ID，ID字符串。
  --attributes.[N].quality_infos.[N].result_description
    optional    string    body    结果说明。
  --attributes.[N].quality_infos.[N].show_control
    optional    integer    body    是否要显示正则表达式。
  --attributes.[N].quality_infos.[N].table_id
    optional    string    body    表ID，只读，ID字符串。
  --attributes.[N].quality_infos.[N].update_by
    optional    string    body    更新人，只读。
  --attributes.[N].quality_infos.[N].update_time
    optional    string    body    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --attributes.[N].related_logic_attr_id
    optional    string    body    关联逻辑属性ID，ID字符串。
  --attributes.[N].related_logic_attr_name
    optional    string    body    关联逻辑实体属性中文名称
  --attributes.[N].related_logic_attr_name_en
    optional    string    body    关联逻辑实体属性英文名称
  --attributes.[N].secrecy_levels.[N].create_by
    optional    string    body    创建人。
  --attributes.[N].secrecy_levels.[N].create_time
    optional    string    body    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --attributes.[N].secrecy_levels.[N].description
    optional    string    body    密级描述。
  --attributes.[N].secrecy_levels.[N].id
    optional    string    body    密级ID，ID字符串。
  --attributes.[N].secrecy_levels.[N].name
    optional    string    body    密级名。
  --attributes.[N].secrecy_levels.[N].new_biz.biz_id
    optional    string    body    业务ID，ID字符串。
  --attributes.[N].secrecy_levels.[N].new_biz.biz_info
    optional    string    body    业务对象信息。
  --attributes.[N].secrecy_levels.[N].new_biz.biz_type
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
  --attributes.[N].secrecy_levels.[N].new_biz.biz_version
    optional    integer    body    业务版本，只读。
  --attributes.[N].secrecy_levels.[N].new_biz.create_time
    optional    string    body    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --attributes.[N].secrecy_levels.[N].new_biz.id
    optional    string    body    ID信息，ID字符串。
  --attributes.[N].secrecy_levels.[N].new_biz.status
    optional    string    body    实体的发布状态，只读，创建和更新时无需填写。
    枚举值：
      - DRAFT: 草稿
      - PUBLISH_DEVELOPING: 发布待审核
      - PUBLISHED: 已发布
      - OFFLINE_DEVELOPING: 下线待审核
      - OFFLINE: 已下线
      - REJECT: 已驳回
  --attributes.[N].secrecy_levels.[N].new_biz.update_time
    optional    string    body    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --attributes.[N].secrecy_levels.[N].slevel
    optional    integer    body    密级等级。
  --attributes.[N].secrecy_levels.[N].update_by
    optional    string    body    更新人。
  --attributes.[N].secrecy_levels.[N].update_time
    optional    string    body    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --attributes.[N].secrecy_levels.[N].uuid
    optional    string    body    数据安全主键。
  --attributes.[N].self_defined_fields.[N].fd_name_ch
    optional    string    body    自定义项中文名。
  --attributes.[N].self_defined_fields.[N].fd_name_en
    optional    string    body    自定义项英文名。
  --attributes.[N].self_defined_fields.[N].fd_value
    optional    string    body    属性值。
  --attributes.[N].self_defined_fields.[N].not_null
    optional    boolean    body    是否必填。
  --attributes.[N].stand_row_id
    optional    string    body    关联的数据标准的ID，ID字符串。
  --attributes.[N].stand_row_name
    optional    string    body    关联的数据标准名称，只读。
  --attributes.[N].table_model_id
    optional    string    body    所属关系建模的模型ID，ID字符串。
  --attributes.[N].tags.[N].create_by
    optional    string    body    创建人。
  --attributes.[N].tags.[N].create_time
    optional    string    body    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --attributes.[N].tags.[N].description
    optional    string    body    描述。
  --attributes.[N].tags.[N].id
    optional    string    body    编码，ID字符串。
  --attributes.[N].tags.[N].name
    optional    string    body    标签名。
  --attributes.[N].tags.[N].new_biz.biz_id
    optional    string    body    业务ID，ID字符串。
  --attributes.[N].tags.[N].new_biz.biz_info
    optional    string    body    业务对象信息。
  --attributes.[N].tags.[N].new_biz.biz_type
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
  --attributes.[N].tags.[N].new_biz.biz_version
    optional    integer    body    业务版本，只读。
  --attributes.[N].tags.[N].new_biz.create_time
    optional    string    body    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --attributes.[N].tags.[N].new_biz.id
    optional    string    body    ID信息，ID字符串。
  --attributes.[N].tags.[N].new_biz.status
    optional    string    body    实体的发布状态，只读，创建和更新时无需填写。
    枚举值：
      - DRAFT: 草稿
      - PUBLISH_DEVELOPING: 发布待审核
      - PUBLISHED: 已发布
      - OFFLINE_DEVELOPING: 下线待审核
      - OFFLINE: 已下线
      - REJECT: 已驳回
  --attributes.[N].tags.[N].new_biz.update_time
    optional    string    body    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --attributes.[N].tags.[N].update_by
    optional    string    body    更新人。
  --attributes.[N].tags.[N].update_time
    optional    string    body    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --attributes.[N].update_by
    optional    string    body    更新人。
  --attributes.[N].update_time
    optional    string    body    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --biz_catalog_id
    optional    string    body    归属的业务分类的ID，ID字符串。
  --business_asset
    optional    string    body    同步状态。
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
  --catalog_path
    optional    string    body    归属的业务分类的路径，格式： {"l1Id":"958408897973161984","l2Id":"958408897973161985","l3Id":"958408897973161986"}。
  --configs
    optional    string    body    其他配置。
  --create_by
    optional    string    body    创建人，只读。
  --create_time
    optional    string    body    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --data_format
    optional    string    body    数据格式。
  --data_quality
    optional    string    body    同步状态。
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
  --db_name
    optional    string    body    数据库名。
  --dev_physical_table
    optional    string    body    同步状态。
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
  --dev_version
    optional    string    body    开发环境版本，ID字符串。
  --dev_version_name
    optional    string    body    开发环境版本名称
  --dirty_out_database
    optional    string    body    异常数据输出库。
  --dirty_out_prefix
    optional    string    body    异常表前缀。
  --dirty_out_suffix
    optional    string    body    异常表后缀。
  --dirty_out_switch
    optional    boolean    body    异常数据输出开关。
  --distribute
    optional    string    body    DISTRIBUTE BY [HASH(column)|REPLICATION]。
    枚举值：
      - HASH: 对指定的列进行Hash，通过映射，把数据分布到指定DN
      - REPLICATION: 表的每一行存在所有数据节点（DN）中，即每个数据节点都有完整的表数据
  --distribute_column
    optional    string    body    DISTRIBUTE BY HASH column.
  --dlf_task_id
    optional    string    body    DLF作业ID。
  --dw_id
    optional    string    body    数据连接ID。
  --dw_name
    optional    string    body    数据连接名称，只读，创建和更新时无需填写。
  --env_type
    optional    string    body    开发生产环境类型。
    枚举值：
      - INVALID_TYPE: 无效环境
      - DEV_TYPE: 开发环境
      - PROD_TYPE: 生产环境
      - DEV_PROD_TYPE: 开发生产环境
  --extend_info
    optional    string    body    扩展信息。
  --has_related_logic_table
    optional    boolean    body    是否关联了逻辑实体
  --has_related_physical_table
    optional    boolean    body    是否关联了物理表
  --is_partition
    optional    boolean    body    是否分区表，只读。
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
  --l3_id
    optional    string    body    业务对象ID，只读，ID字符串。
  --logic_tb_guid
    optional    string    body    逻辑实体的guid，只读。
  --logic_tb_id
    optional    string    body    逻辑实体的ID，ID字符串。
  --mappings.[N].create_by
    optional    string    body    创建人。
  --mappings.[N].create_time
    optional    string    body    创建时间，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --mappings.[N].description
    optional    string    body    描述。
  --mappings.[N].details.[N].create_by
    optional    string    body    创建人。
  --mappings.[N].details.[N].create_time
    optional    string    body    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --mappings.[N].details.[N].id
    optional    string    body    编码，ID字符串。
  --mappings.[N].details.[N].mapping_id
    optional    string    body    名称。
  --mappings.[N].details.[N].remark
    optional    string    body    备注。
  --mappings.[N].details.[N].src_attr_id_list.[N]
    optional    array<string>    body    源表字段ID数组，只读，ID字符串。
  --mappings.[N].details.[N].src_attr_ids
    optional    string    body    源表字段ID。
  --mappings.[N].details.[N].src_attr_names.[N]
    optional    array<string>    body    源表字段名称数组，只读。
  --mappings.[N].details.[N].src_table_db_names.[N]
    optional    array<string>    body    源表db名称数组，只读。
  --mappings.[N].details.[N].src_table_id_list.[N]
    optional    array<string>    body    源表ID数组，只读，ID字符串。
  --mappings.[N].details.[N].src_table_ids
    optional    string    body    源表ID。
  --mappings.[N].details.[N].src_table_model_ids.[N]
    optional    array<string>    body    源表在关系建模中的模型ID数组，只读，ID字符串。
  --mappings.[N].details.[N].src_table_names.[N]
    optional    array<string>    body    源表名称数组，只读。
  --mappings.[N].details.[N].target_attr
    optional    object    body    目标属性。
  --mappings.[N].details.[N].target_attr_id
    optional    string    body    目的字段ID，ID字符串。
  --mappings.[N].details.[N].target_attr_name
    optional    string    body    目的字段排序。
  --mappings.[N].details.[N].update_by
    optional    string    body    更新人。
  --mappings.[N].details.[N].update_time
    optional    string    body    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --mappings.[N].id
    optional    string    body    编码，ID字符串。
  --mappings.[N].name
    optional    string    body    名称。
  --mappings.[N].source_fields.[N].changed
    optional    boolean    body    字段是否发生变化。
  --mappings.[N].source_fields.[N].field_ids
    optional    string    body    来源字段ID，多个ID以逗号分隔。
  --mappings.[N].source_fields.[N].field_names.[N]
    optional    array<string>    body    来源字段名称列表。
  --mappings.[N].source_fields.[N].target_field_id
    optional    string    body    目标字段ID，当前表的某个字段，ID字符串。
  --mappings.[N].source_fields.[N].target_field_name
    optional    string    body    目标字段编码。
  --mappings.[N].source_fields.[N].transform_expression
    optional    string    body    转换表达式。
  --mappings.[N].source_tables.[N].join_fields.[N].field1_id
    optional    string    body    属性1ID，ID字符串。
  --mappings.[N].source_tables.[N].join_fields.[N].field1_name
    optional    string    body    属性1名称。
  --mappings.[N].source_tables.[N].join_fields.[N].field2_id
    optional    string    body    属性2ID，ID字符串。
  --mappings.[N].source_tables.[N].join_fields.[N].field2_name
    optional    string    body    属性2名称。
  --mappings.[N].source_tables.[N].join_type
    optional    string    body    关联类型。
    枚举值：
      - LEFT: 左外连接
      - RIGHT: 右外连接
      - INNER: 内连接
      - FULL: 全连接
  --mappings.[N].source_tables.[N].table1_id
    optional    string    body    表1ID，ID字符串。
  --mappings.[N].source_tables.[N].table1_name
    optional    string    body    表1名称。
  --mappings.[N].source_tables.[N].table2_id
    optional    string    body    表2ID，ID字符串。
  --mappings.[N].source_tables.[N].table2_name
    optional    string    body    表2名称。
  --mappings.[N].src_model_id
    optional    string    body    来源表在关系建模中的模型ID，ID字符串。
  --mappings.[N].src_model_name
    optional    string    body    来源模型名称。
  --mappings.[N].target_table_id
    optional    string    body    目的表ID，ID字符串。
  --mappings.[N].target_table_name
    optional    string    body    目的表名称。
  --mappings.[N].update_by
    optional    string    body    更新人。
  --mappings.[N].update_time
    optional    string    body    更新时间，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --mappings.[N].view_text
    optional    string    body    采集的视图来源，dws视图逆向使用。
  --meta_data_link
    optional    string    body    同步状态。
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
  --model.biz_catalog_ids
    optional    string    body    关联的业务分层的ID列表 {"l1Ids":[],"l2Ids":[],"l3Ids":[]}。
  --model.create_by
    optional    string    body    创建人。
  --model.create_time
    optional    string    body    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --model.databases.[N]
    optional    array<string>    body    数据库名称数组。
  --model.description
    optional    string    body    描述。
  --model.dw_type
    optional    string    body    数据连接类型，对应表所在的数仓类型，取值可以为DLI、DWS、MRS_HIVE、POSTGRESQL、MRS_SPARK、CLICKHOUSE、MYSQL、ORACLE和DORIS等。
  --model.frequent
    optional    boolean    body    是否为常用。
  --model.id
    optional    string    body    编号，ID字符串。
  --model.is_physical
    optional    boolean    body    是否为物理表。
  --model.level
    optional    string    body    数据治理分层。
    枚举值：
      - SDI: 贴源数据层
      - DWI: 数据整合层
      - DWR: 数据报告层
      - DM:  数据集市层
  --model.name
    optional    string    body    工作区名字。
  --model.table_model_prefix
    optional    string    body    模型校验前缀，长度不超过100，数字字母下划线组成，字母开头
  --model.top
    optional    boolean    body    分层治理。
  --model.type
    optional    string    body    工作区类型枚举。
    枚举值：
      - THIRD_NF: 关系建模
      - DIMENSION: 维度建模
  --model.update_by
    optional    string    body    更新人。
  --model.update_time
    optional    string    body    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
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
  --obs_bucket
    optional    string    body    obs桶。
  --obs_location
    optional    string    body    obs路径。
  --owner
    optional    string    body    责任人。
  --parent_table_code
    optional    string    body    父表编码，只读。
  --parent_table_id
    optional    string    body    父表ID，ID字符串。
  --parent_table_name
    optional    string    body    父表名称，只读。
  --partition_conf
    optional    string    body    分区表达式
  --physical_table
    optional    string    body    同步状态。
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
  --prod_version
    optional    string    body    生产环境版本，ID字符串。
  --prod_version_name
    optional    string    body    生产环境版本名称
  --quality_id
    optional    string    body    质量ID，ID字符串。
  --quality_owner
    optional    string    body    质量责任人。
  --queue_name
    optional    string    body    dli数据连接执行sql所需的队列，数据连接类型为DLI时必须。
  --relations.[N].create_by
    optional    string    body    创建人。
  --relations.[N].create_time
    optional    string    body    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --relations.[N].id
    optional    string    body    编码，ID字符串。
  --relations.[N].mappings.[N].create_by
    optional    string    body    创建人。
  --relations.[N].mappings.[N].create_time
    optional    string    body    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --relations.[N].mappings.[N].id
    optional    string    body    编码，ID字符串。
  --relations.[N].mappings.[N].relation_id
    optional    string    body    关系ID，ID字符串。
  --relations.[N].mappings.[N].source_field_id
    optional    string    body    源字段ID，ID字符串。
  --relations.[N].mappings.[N].source_field_name
    optional    string    body    源表名称。
  --relations.[N].mappings.[N].target_field_id
    optional    string    body    目标字段ID，ID字符串。
  --relations.[N].mappings.[N].target_field_name
    optional    string    body    目的表名称。
  --relations.[N].mappings.[N].update_by
    optional    string    body    更新人。
  --relations.[N].mappings.[N].update_time
    optional    string    body    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --relations.[N].name
    optional    string    body    关系名称。
  --relations.[N].role
    optional    string    body    角色。
  --relations.[N].source_table_id
    optional    string    body    源表ID，ID字符串。
  --relations.[N].source_table_name
    optional    string    body    源表名称。
  --relations.[N].source_type
    optional    string    body    关系类型，只读。
    枚举值：
      - ONE: 表示每条子（父）逻辑实体数据在父（子）逻辑实体中有且只有一条数据与之对应。
      - ZERO_OR_ONE: 表示每条子（父）逻辑实体数据在父（子）逻辑实体中最多有一条数据与之对应。
      - ZERO_OR_N: 表示每条子（父）逻辑实体数据在父（子）逻辑实体中可能有多条数据与之对应。
      - ONE_OR_N: 表示每条子（父）逻辑实体数据在父（子）逻辑实体中至少有一条数据与之对应。
  --relations.[N].target_table_id
    optional    string    body    目标表ID，ID字符串。
  --relations.[N].target_table_name
    optional    string    body    目的表名称。
  --relations.[N].target_type
    optional    string    body    关系类型，只读。
    枚举值：
      - ONE: 表示每条子（父）逻辑实体数据在父（子）逻辑实体中有且只有一条数据与之对应。
      - ZERO_OR_ONE: 表示每条子（父）逻辑实体数据在父（子）逻辑实体中最多有一条数据与之对应。
      - ZERO_OR_N: 表示每条子（父）逻辑实体数据在父（子）逻辑实体中可能有多条数据与之对应。
      - ONE_OR_N: 表示每条子（父）逻辑实体数据在父（子）逻辑实体中至少有一条数据与之对应。
  --relations.[N].tenant_id
    optional    string    body    租户ID。
  --relations.[N].update_by
    optional    string    body    更新人。
  --relations.[N].update_time
    optional    string    body    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --reversed
    optional    boolean    body    是否是逆向的。
  --schema
    optional    string    body    DWS类型需要。
  --self_defined_fields.[N].fd_name_ch
    optional    string    body    自定义项中文名。
  --self_defined_fields.[N].fd_name_en
    optional    string    body    自定义项英文名。
  --self_defined_fields.[N].fd_value
    optional    string    body    属性值。
  --self_defined_fields.[N].not_null
    optional    boolean    body    是否必填。
  --status
    optional    string    body    实体的发布状态，只读，创建和更新时无需填写。
    枚举值：
      - DRAFT: 草稿
      - PUBLISH_DEVELOPING: 发布待审核
      - PUBLISHED: 已发布
      - OFFLINE_DEVELOPING: 下线待审核
      - OFFLINE: 已下线
      - REJECT: 已驳回
  --summary_status
    optional    string    body    同步状态。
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
  --table_type
    optional    string    body    表类型，只读。
  --tags.[N].create_by
    optional    string    body    创建人。
  --tags.[N].create_time
    optional    string    body    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --tags.[N].description
    optional    string    body    描述。
  --tags.[N].id
    optional    string    body    编码，ID字符串。
  --tags.[N].name
    optional    string    body    标签名。
  --tags.[N].new_biz.biz_id
    optional    string    body    业务ID，ID字符串。
  --tags.[N].new_biz.biz_info
    optional    string    body    业务对象信息。
  --tags.[N].new_biz.biz_type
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
  --tags.[N].new_biz.biz_version
    optional    integer    body    业务版本，只读。
  --tags.[N].new_biz.create_time
    optional    string    body    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --tags.[N].new_biz.id
    optional    string    body    ID信息，ID字符串。
  --tags.[N].new_biz.status
    optional    string    body    实体的发布状态，只读，创建和更新时无需填写。
    枚举值：
      - DRAFT: 草稿
      - PUBLISH_DEVELOPING: 发布待审核
      - PUBLISHED: 已发布
      - OFFLINE_DEVELOPING: 下线待审核
      - OFFLINE: 已下线
      - REJECT: 已驳回
  --tags.[N].new_biz.update_time
    optional    string    body    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --tags.[N].update_by
    optional    string    body    更新人。
  --tags.[N].update_time
    optional    string    body    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --tb_guid
    optional    string    body    表物化后的guid，只读。
  --tb_id
    optional    string    body    数据表ID，只读。
  --technical_asset
    optional    string    body    同步状态。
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
  --update_by
    optional    string    body    更新人，只读。
  --update_time
    optional    string    body    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --use_recently_partition
    optional    boolean    body    是否使用最新分区。
```

## 请求示例

1. 执行 `hcloud DataArtsStudio UpdateTableModel --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio UpdateTableModel --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "alias": "value",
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
    "attributes": [
      {
        "alias": "value",
        "code": "value",
        "create_by": "value",
        "create_time": "value",
        "data_type": "value",
        "data_type_extend": "value",
        "description": "value",
        "domain_type": "value",
        "extend_field": true,
        "id": "value",
        "is_foreign_key": true,
        "is_partition_key": true,
        "is_primary_key": true,
        "name_ch": "value",
        "name_en": "value",
        "not_null": true,
        "obs_location": "value",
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
        "related_logic_attr_id": "value",
        "related_logic_attr_name": "value",
        "related_logic_attr_name_en": "value",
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
        "table_model_id": "value",
        "tags": [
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
            "update_by": "value",
            "update_time": "value"
          }
        ],
        "update_by": "value",
        "update_time": "value"
      }
    ],
    "biz_catalog_id": "value",
    "business_asset": "value",
    "catalog_path": "value",
    "configs": "value",
    "create_by": "value",
    "create_time": "value",
    "data_format": "value",
    "data_quality": "value",
    "db_name": "value",
    "description": "value",
    "dev_physical_table": "value",
    "dev_version": "value",
    "dev_version_name": "value",
    "dirty_out_database": "value",
    "dirty_out_prefix": "value",
    "dirty_out_suffix": "value",
    "dirty_out_switch": true,
    "distribute": "value",
    "distribute_column": "value",
    "dlf_task_id": "value",
    "dw_id": "value",
    "dw_name": "value",
    "dw_type": "value",
    "env_type": "value",
    "extend_info": "value",
    "has_related_logic_table": true,
    "has_related_physical_table": true,
    "id": "value",
    "is_partition": true,
    "l1": "value",
    "l1_id": "value",
    "l2": "value",
    "l2_id": "value",
    "l3": "value",
    "l3_id": "value",
    "logic_tb_guid": "value",
    "logic_tb_id": "value",
    "logic_tb_name": "value",
    "mappings": [
      {
        "create_by": "value",
        "create_time": "value",
        "description": "value",
        "details": [
          {
            "create_by": "value",
            "create_time": "value",
            "id": "value",
            "mapping_id": "value",
            "remark": "value",
            "src_attr_id_list": [
              {}
            ],
            "src_attr_ids": "value",
            "src_attr_names": [
              {}
            ],
            "src_table_db_names": [
              {}
            ],
            "src_table_id_list": [
              {}
            ],
            "src_table_ids": "value",
            "src_table_model_ids": [
              {}
            ],
            "src_table_names": [
              {}
            ],
            "target_attr": "value",
            "target_attr_id": "value",
            "target_attr_name": "value",
            "update_by": "value",
            "update_time": "value"
          }
        ],
        "id": "value",
        "name": "value",
        "source_fields": [
          {
            "changed": true,
            "field_ids": "value",
            "field_names": [
              {}
            ],
            "target_field_id": "value",
            "target_field_name": "value",
            "transform_expression": "value"
          }
        ],
        "source_tables": [
          {
            "join_fields": [
              {
                "field1_id": "value",
                "field1_name": "value",
                "field2_id": "value",
                "field2_name": "value"
              }
            ],
            "join_type": "value",
            "table1_id": "value",
            "table1_name": "value",
            "table2_id": "value",
            "table2_name": "value"
          }
        ],
        "src_model_id": "value",
        "src_model_name": "value",
        "target_table_id": "value",
        "target_table_name": "value",
        "update_by": "value",
        "update_time": "value",
        "view_text": "value"
      }
    ],
    "meta_data_link": "value",
    "model": {
      "biz_catalog_ids": "value",
      "create_by": "value",
      "create_time": "value",
      "databases": [
        {}
      ],
      "description": "value",
      "dw_type": "value",
      "frequent": true,
      "id": "value",
      "is_physical": true,
      "level": "value",
      "name": "value",
      "table_model_prefix": "value",
      "top": true,
      "type": "value",
      "update_by": "value",
      "update_time": "value"
    },
    "model_id": "value",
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
    "obs_bucket": "value",
    "obs_location": "value",
    "owner": "value",
    "parent_table_code": "value",
    "parent_table_id": "value",
    "parent_table_name": "value",
    "partition_conf": "value",
    "physical_table": "value",
    "prod_version": "value",
    "prod_version_name": "value",
    "quality_id": "value",
    "quality_owner": "value",
    "queue_name": "value",
    "relations": [
      {
        "create_by": "value",
        "create_time": "value",
        "id": "value",
        "mappings": [
          {
            "create_by": "value",
            "create_time": "value",
            "id": "value",
            "relation_id": "value",
            "source_field_id": "value",
            "source_field_name": "value",
            "target_field_id": "value",
            "target_field_name": "value",
            "update_by": "value",
            "update_time": "value"
          }
        ],
        "name": "value",
        "role": "value",
        "source_table_id": "value",
        "source_table_name": "value",
        "source_type": "value",
        "target_table_id": "value",
        "target_table_name": "value",
        "target_type": "value",
        "tenant_id": "value",
        "update_by": "value",
        "update_time": "value"
      }
    ],
    "reversed": true,
    "schema": "value",
    "self_defined_fields": [
      {
        "fd_name_ch": "value",
        "fd_name_en": "value",
        "fd_value": "value",
        "not_null": true
      }
    ],
    "status": "value",
    "summary_status": "value",
    "table_type": "value",
    "tags": [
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
        "update_by": "value",
        "update_time": "value"
      }
    ],
    "tb_guid": "value",
    "tb_id": "value",
    "tb_name": "value",
    "technical_asset": "value",
    "update_by": "value",
    "update_time": "value",
    "use_recently_partition": true
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio UpdateTableModel --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.value.id
    string    编码，ID字符串。
  data.value.model_id
    string    所属关系建模的模型ID，ID字符串。
  data.value.parent_table_id
    string    父表ID，ID字符串。
  data.value.parent_table_name
    string    父表名称，只读。
  data.value.parent_table_code
    string    父表编码，只读。
  data.value.related_logic_table_id
    string    关联逻辑实体的ID，ID字符串。
  data.value.related_logic_table_name
    string    关联逻辑实体的名称。
  data.value.related_logic_table_model_id
    string    关联逻辑实体的模型ID，ID字符串。
  data.value.related_logic_table_model_name
    string    关联逻辑实体的模型名称。
  data.value.model.id
    string    编号，ID字符串。
  data.value.model.name
    string    工作区名字。
  data.value.model.description
    string    描述。
  data.value.model.is_physical
    boolean    是否为物理表。
  data.value.model.frequent
    boolean    是否为常用。
  data.value.model.top
    boolean    分层治理。
  data.value.model.level
    string    数据治理分层。
    枚举值：
      - SDI: 贴源数据层
      - DWI: 数据整合层
      - DWR: 数据报告层
      - DM:  数据集市层
  data.value.model.dw_type
    string    数据连接类型，对应表所在的数仓类型，取值可以为DLI、DWS、MRS_HIVE、POSTGRESQL、MRS_SPARK、CLICKHOUSE、MYSQL、ORACLE和DORIS等。
  data.value.model.create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.model.update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.model.create_by
    string    创建人。
  data.value.model.update_by
    string    更新人。
  data.value.model.type
    string    工作区类型枚举。
    枚举值：
      - THIRD_NF: 关系建模
      - DIMENSION: 维度建模
  data.value.model.biz_catalog_ids
    string    关联的业务分层的ID列表 {"l1Ids":[],"l2Ids":[],"l3Ids":[]}。
  data.value.model.databases.[N]
    array<string>    数据库名称数组。
  data.value.model.table_model_prefix
    string    模型校验前缀，长度不超过100，数字字母下划线组成，字母开头
  data.value.data_format
    string    数据格式。
  data.value.obs_bucket
    string    obs桶。
  data.value.obs_location
    string    外表路径
  data.value.configs
    string    其他配置。
  data.value.table_type
    string    表类型，只读。
  data.value.owner
    string    负责人。
  data.value.tb_name
    string    表名。
  data.value.dw_id
    string    数据连接ID。
  data.value.db_name
    string    数据库名。
  data.value.queue_name
    string    dli数据连接执行sql所需的队列，数据连接类型为DLI时必须。
  data.value.schema
    string    DWS类型需要。
  data.value.extend_info
    string    扩展信息。
  data.value.tb_guid
    string    表物化后的guid，只读。
  data.value.tb_id
    string    数据表ID，只读。
  data.value.logic_tb_name
    string    逻辑实体名。
  data.value.logic_tb_guid
    string    逻辑实体的guid，只读。
  data.value.description
    string    描述。
  data.value.status
    string    实体的发布状态，只读，创建和更新时无需填写。
    枚举值：
      - DRAFT: 草稿
      - PUBLISH_DEVELOPING: 发布待审核
      - PUBLISHED: 已发布
      - OFFLINE_DEVELOPING: 下线待审核
      - OFFLINE: 已下线
      - REJECT: 已驳回
  data.value.logic_tb_id
    string    逻辑实体的ID，ID字符串。
  data.value.biz_catalog_id
    string    归属的业务分类的id，ID字符串。
  data.value.catalog_path
    string    归属的业务分类的路径 {"l1Id":"","l2Id":"","l3Id":""}。
  data.value.create_by
    string    创建人，只读。
  data.value.update_by
    string    更新人，只读。
  data.value.create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.tags.[N].id
    string    编码，ID字符串。
  data.value.tags.[N].tag_id
    string    标签ID，ID字符串。
  data.value.tags.[N].tag_name
    string    标签名称。
  data.value.tags.[N].biz_id
    string    实体ID，ID字符串。
  data.value.tags.[N].biz_type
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
  data.value.tags.[N].create_by
    string    创建人。
  data.value.tags.[N].update_by
    string    更新人。
  data.value.tags.[N].create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.tags.[N].update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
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
  data.value.attributes.[N].id
    string    编码，ID字符串。
  data.value.attributes.[N].name_en
    string    字段名。
  data.value.attributes.[N].name_ch
    string    业务属性。
  data.value.attributes.[N].description
    string    描述。
  data.value.attributes.[N].obs_location
    string    obs路径，子路径。
  data.value.attributes.[N].create_by
    string    创建人。
  data.value.attributes.[N].update_by
    string    更新人。
  data.value.attributes.[N].data_type
    string    字段类型。
  data.value.attributes.[N].domain_type
    string    字段类型所属域。
    枚举值：
      - NUMBER: 数字类型
      - STRING: 字符类型
      - DATETIME: 日期类型
      - BLOB: 大对象(BLOB)
      - OTHER: 其它类型
  data.value.attributes.[N].data_type_extend
    string    数据类型扩展字段。
  data.value.attributes.[N].is_primary_key
    boolean    是否主键。
  data.value.attributes.[N].is_partition_key
    boolean    是否分区键。
  data.value.attributes.[N].is_foreign_key
    boolean    是否外键。
  data.value.attributes.[N].extend_field
    boolean    是否继承的属性。
  data.value.attributes.[N].not_null
    boolean    是否不为空。
  data.value.attributes.[N].ordinal
    integer    序号。
  data.value.attributes.[N].table_model_id
    string    所属关系建模的模型ID，ID字符串。
  data.value.attributes.[N].create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.attributes.[N].update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.attributes.[N].tags.[N].id
    string    编码，ID字符串。
  data.value.attributes.[N].tags.[N].name
    string    标签名。
  data.value.attributes.[N].tags.[N].description
    string    描述。
  data.value.attributes.[N].tags.[N].create_by
    string    创建人。
  data.value.attributes.[N].tags.[N].update_by
    string    更新人。
  data.value.attributes.[N].tags.[N].create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.attributes.[N].tags.[N].update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.attributes.[N].tags.[N].new_biz.id
    string    ID信息，ID字符串。
  data.value.attributes.[N].tags.[N].new_biz.biz_type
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
  data.value.attributes.[N].tags.[N].new_biz.biz_id
    string    业务ID，ID字符串。
  data.value.attributes.[N].tags.[N].new_biz.biz_info
    string    业务对象信息。
  data.value.attributes.[N].tags.[N].new_biz.status
    string    实体的发布状态，只读，创建和更新时无需填写。
    枚举值：
      - DRAFT: 草稿
      - PUBLISH_DEVELOPING: 发布待审核
      - PUBLISHED: 已发布
      - OFFLINE_DEVELOPING: 下线待审核
      - OFFLINE: 已下线
      - REJECT: 已驳回
  data.value.attributes.[N].tags.[N].new_biz.biz_version
    integer    业务版本，只读。
  data.value.attributes.[N].tags.[N].new_biz.create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.attributes.[N].tags.[N].new_biz.update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.attributes.[N].secrecy_levels.[N].id
    string    密级ID，ID字符串。
  data.value.attributes.[N].secrecy_levels.[N].uuid
    string    数据安全主键。
  data.value.attributes.[N].secrecy_levels.[N].name
    string    密级名。
  data.value.attributes.[N].secrecy_levels.[N].slevel
    integer    密级等级。
  data.value.attributes.[N].secrecy_levels.[N].description
    string    密级描述。
  data.value.attributes.[N].secrecy_levels.[N].create_by
    string    创建人。
  data.value.attributes.[N].secrecy_levels.[N].update_by
    string    更新人。
  data.value.attributes.[N].secrecy_levels.[N].create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.attributes.[N].secrecy_levels.[N].update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.attributes.[N].secrecy_levels.[N].new_biz.id
    string    ID信息，ID字符串。
  data.value.attributes.[N].secrecy_levels.[N].new_biz.biz_type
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
  data.value.attributes.[N].secrecy_levels.[N].new_biz.biz_id
    string    业务ID，ID字符串。
  data.value.attributes.[N].secrecy_levels.[N].new_biz.biz_info
    string    业务对象信息。
  data.value.attributes.[N].secrecy_levels.[N].new_biz.status
    string    实体的发布状态，只读，创建和更新时无需填写。
    枚举值：
      - DRAFT: 草稿
      - PUBLISH_DEVELOPING: 发布待审核
      - PUBLISHED: 已发布
      - OFFLINE_DEVELOPING: 下线待审核
      - OFFLINE: 已下线
      - REJECT: 已驳回
  data.value.attributes.[N].secrecy_levels.[N].new_biz.biz_version
    integer    业务版本，只读。
  data.value.attributes.[N].secrecy_levels.[N].new_biz.create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.attributes.[N].secrecy_levels.[N].new_biz.update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.attributes.[N].stand_row_id
    string    关联的数据标准的ID，ID字符串。
  data.value.attributes.[N].stand_row_name
    string    关联的数据标准名称，只读。
  data.value.attributes.[N].quality_infos.[N].id
    string    编码ID，ID字符串。
  data.value.attributes.[N].quality_infos.[N].table_id
    string    表ID，只读，ID字符串。
  data.value.attributes.[N].quality_infos.[N].attr_id
    string    属性ID，只读，ID字符串。
  data.value.attributes.[N].quality_infos.[N].biz_type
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
  data.value.attributes.[N].quality_infos.[N].data_quality_id
    string    质量ID，ID字符串。
  data.value.attributes.[N].quality_infos.[N].show_control
    integer    是否要显示正则表达式。
  data.value.attributes.[N].quality_infos.[N].data_quality_name
    string    质量名称。
  data.value.attributes.[N].quality_infos.[N].alert_conf
    string    告警配置。
  data.value.attributes.[N].quality_infos.[N].expression
    string    正则相关校验规则中正则配置。
  data.value.attributes.[N].quality_infos.[N].extend_info
    string    扩展信息。
  data.value.attributes.[N].quality_infos.[N].from_standard
    boolean    是否来源于数据标准质量配置，只读。
  data.value.attributes.[N].quality_infos.[N].result_description
    string    结果说明。
  data.value.attributes.[N].quality_infos.[N].create_by
    string    创建人，只读。
  data.value.attributes.[N].quality_infos.[N].update_by
    string    更新人，只读。
  data.value.attributes.[N].quality_infos.[N].create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.attributes.[N].quality_infos.[N].update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.attributes.[N].alias
    string    别名。
  data.value.attributes.[N].self_defined_fields.[N].fd_name_ch
    string    自定义项中文名。
  data.value.attributes.[N].self_defined_fields.[N].fd_name_en
    string    自定义项英文名。
  data.value.attributes.[N].self_defined_fields.[N].not_null
    boolean    是否必填。
  data.value.attributes.[N].self_defined_fields.[N].fd_value
    string    属性值。
  data.value.attributes.[N].code
    string    逻辑属性编码
  data.value.attributes.[N].related_logic_attr_id
    string    关联逻辑属性ID，ID字符串。
  data.value.attributes.[N].related_logic_attr_name
    string    关联逻辑实体属性中文名称
  data.value.attributes.[N].related_logic_attr_name_en
    string    关联逻辑实体属性英文名称
  data.value.mappings.[N].id
    string    编码，ID字符串。
  data.value.mappings.[N].name
    string    名称。
  data.value.mappings.[N].description
    string    描述。
  data.value.mappings.[N].target_table_id
    string    目的表ID，ID字符串。
  data.value.mappings.[N].src_model_id
    string    来源表在关系建模中的模型ID，ID字符串。
  data.value.mappings.[N].src_model_name
    string    来源模型名称。
  data.value.mappings.[N].view_text
    string    采集的视图来源，dws视图逆向使用。
  data.value.mappings.[N].target_table_name
    string    目的表名称。
  data.value.mappings.[N].details.[N].id
    string    编码，ID字符串。
  data.value.mappings.[N].details.[N].mapping_id
    string    名称。
  data.value.mappings.[N].details.[N].target_attr_id
    string    目的字段ID，ID字符串。
  data.value.mappings.[N].details.[N].target_attr_name
    string    目的字段排序。
  data.value.mappings.[N].details.[N].src_table_ids
    string    源表ID。
  data.value.mappings.[N].details.[N].src_table_names.[N]
    array<string>    源表名称数组，只读。
  data.value.mappings.[N].details.[N].src_table_db_names.[N]
    array<string>    源表db名称数组，只读。
  data.value.mappings.[N].details.[N].src_table_model_ids.[N]
    array<string>    源表在关系建模中的模型ID数组，只读，ID字符串。
  data.value.mappings.[N].details.[N].src_table_id_list.[N]
    array<string>    源表ID数组，只读，ID字符串。
  data.value.mappings.[N].details.[N].src_attr_ids
    string    源表字段ID。
  data.value.mappings.[N].details.[N].src_attr_names.[N]
    array<string>    源表字段名称数组，只读。
  data.value.mappings.[N].details.[N].src_attr_id_list.[N]
    array<string>    源表字段ID数组，只读，ID字符串。
  data.value.mappings.[N].details.[N].remark
    string    备注。
  data.value.mappings.[N].details.[N].create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.mappings.[N].details.[N].update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.mappings.[N].details.[N].create_by
    string    创建人。
  data.value.mappings.[N].details.[N].update_by
    string    更新人。
  data.value.mappings.[N].details.[N].target_attr
    object    目标属性。
  data.value.mappings.[N].source_tables.[N].table1_id
    string    表1ID，ID字符串。
  data.value.mappings.[N].source_tables.[N].table2_id
    string    表2ID，ID字符串。
  data.value.mappings.[N].source_tables.[N].table1_name
    string    表1名称。
  data.value.mappings.[N].source_tables.[N].table2_name
    string    表2名称。
  data.value.mappings.[N].source_tables.[N].join_type
    string    关联类型。
    枚举值：
      - LEFT: 左外连接
      - RIGHT: 右外连接
      - INNER: 内连接
      - FULL: 全连接
  data.value.mappings.[N].source_tables.[N].join_fields.[N].field1_id
    string    属性1ID，ID字符串。
  data.value.mappings.[N].source_tables.[N].join_fields.[N].field2_id
    string    属性2ID，ID字符串。
  data.value.mappings.[N].source_tables.[N].join_fields.[N].field1_name
    string    属性1名称。
  data.value.mappings.[N].source_tables.[N].join_fields.[N].field2_name
    string    属性2名称。
  data.value.mappings.[N].source_fields.[N].target_field_id
    string    目标字段ID，当前表的某个字段，ID字符串。
  data.value.mappings.[N].source_fields.[N].target_field_name
    string    目标字段编码。
  data.value.mappings.[N].source_fields.[N].field_ids
    string    来源字段ID，多个ID以逗号分隔。
  data.value.mappings.[N].source_fields.[N].transform_expression
    string    转换表达式。
  data.value.mappings.[N].source_fields.[N].field_names.[N]
    array<string>    来源字段名称列表。
  data.value.mappings.[N].source_fields.[N].changed
    boolean    字段是否发生变化。
  data.value.mappings.[N].create_time
    string    创建时间，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.mappings.[N].update_time
    string    更新时间，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.mappings.[N].create_by
    string    创建人。
  data.value.mappings.[N].update_by
    string    更新人。
  data.value.relations.[N].id
    string    编码，ID字符串。
  data.value.relations.[N].source_table_id
    string    源表ID，ID字符串。
  data.value.relations.[N].target_table_id
    string    目标表ID，ID字符串。
  data.value.relations.[N].name
    string    关系名称。
  data.value.relations.[N].source_table_name
    string    源表名称。
  data.value.relations.[N].target_table_name
    string    目的表名称。
  data.value.relations.[N].role
    string    角色。
  data.value.relations.[N].tenant_id
    string    租户ID。
  data.value.relations.[N].source_type
    string    关系类型，只读。
    枚举值：
      - ONE: 表示每条子（父）逻辑实体数据在父（子）逻辑实体中有且只有一条数据与之对应。
      - ZERO_OR_ONE: 表示每条子（父）逻辑实体数据在父（子）逻辑实体中最多有一条数据与之对应。
      - ZERO_OR_N: 表示每条子（父）逻辑实体数据在父（子）逻辑实体中可能有多条数据与之对应。
      - ONE_OR_N: 表示每条子（父）逻辑实体数据在父（子）逻辑实体中至少有一条数据与之对应。
  data.value.relations.[N].target_type
    string    关系类型，只读。
    枚举值：
      - ONE: 表示每条子（父）逻辑实体数据在父（子）逻辑实体中有且只有一条数据与之对应。
      - ZERO_OR_ONE: 表示每条子（父）逻辑实体数据在父（子）逻辑实体中最多有一条数据与之对应。
      - ZERO_OR_N: 表示每条子（父）逻辑实体数据在父（子）逻辑实体中可能有多条数据与之对应。
      - ONE_OR_N: 表示每条子（父）逻辑实体数据在父（子）逻辑实体中至少有一条数据与之对应。
  data.value.relations.[N].create_by
    string    创建人。
  data.value.relations.[N].update_by
    string    更新人。
  data.value.relations.[N].create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.relations.[N].update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.relations.[N].mappings.[N].id
    string    编码，ID字符串。
  data.value.relations.[N].mappings.[N].relation_id
    string    关系ID，ID字符串。
  data.value.relations.[N].mappings.[N].source_field_id
    string    源字段ID，ID字符串。
  data.value.relations.[N].mappings.[N].target_field_id
    string    目标字段ID，ID字符串。
  data.value.relations.[N].mappings.[N].source_field_name
    string    源表名称。
  data.value.relations.[N].mappings.[N].target_field_name
    string    目的表名称。
  data.value.relations.[N].mappings.[N].create_by
    string    创建人。
  data.value.relations.[N].mappings.[N].update_by
    string    更新人。
  data.value.relations.[N].mappings.[N].create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.relations.[N].mappings.[N].update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.dw_type
    string    数据连接类型，对应表所在的数仓类型，取值可以为DLI、DWS、MRS_HIVE、POSTGRESQL、MRS_SPARK、CLICKHOUSE、MYSQL、ORACLE和DORIS等。
  data.value.dw_name
    string    数据连接名称，只读，创建和更新时无需填写。
  data.value.l1
    string    主题域分组中文名，只读，创建和更新时无需填写。
  data.value.l2
    string    主题域中文名，只读，创建和更新时无需填写。
  data.value.l3
    string    业务对象中文名，只读，创建和更新时无需填写。
  data.value.l1_id
    string    主题域分组ID，只读，ID字符串。
  data.value.l2_id
    string    主题域ID，只读，创建和更新时无需填写。
  data.value.l3_id
    string    业务对象ID，只读，ID字符串。
  data.value.partition_conf
    string    分区表达式。
  data.value.dlf_task_id
    string    DLF作业ID。
  data.value.use_recently_partition
    boolean    是否使用最新分区。
  data.value.reversed
    boolean    是否是逆向的。
  data.value.dirty_out_switch
    boolean    异常数据输出开关。
  data.value.dirty_out_database
    string    异常数据输出库。
  data.value.dirty_out_prefix
    string    异常表前缀。
  data.value.dirty_out_suffix
    string    异常表后缀。
  data.value.quality_owner
    string    质量责任人。
  data.value.quality_id
    string    质量ID，ID字符串。
  data.value.distribute
    string    DISTRIBUTE BY [HASH(column)|REPLICATION]。
    枚举值：
      - HASH: 对指定的列进行Hash，通过映射，把数据分布到指定DN
      - REPLICATION: 表的每一行存在所有数据节点（DN）中，即每个数据节点都有完整的表数据
  data.value.distribute_column
    string    DISTRIBUTE BY HASH column.
  data.value.is_partition
    boolean    是否分区表，只读。
  data.value.physical_table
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
  data.value.dev_physical_table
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
  data.value.technical_asset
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
  data.value.business_asset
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
  data.value.meta_data_link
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
  data.value.data_quality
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
  data.value.summary_status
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
  data.value.dev_version
    string    开发环境版本，ID字符串。
  data.value.prod_version
    string    生产环境版本，ID字符串。
  data.value.dev_version_name
    string    开发环境版本名称。
  data.value.prod_version_name
    string    生产环境版本名称。
  data.value.env_type
    string    开发生产环境类型。
    枚举值：
      - INVALID_TYPE: 无效环境
      - DEV_TYPE: 开发环境
      - PROD_TYPE: 生产环境
      - DEV_PROD_TYPE: 开发生产环境
  data.value.alias
    string    别名。
  data.value.self_defined_fields.[N].fd_name_ch
    string    自定义项中文名。
  data.value.self_defined_fields.[N].fd_name_en
    string    自定义项英文名。
  data.value.self_defined_fields.[N].not_null
    boolean    是否必填。
  data.value.self_defined_fields.[N].fd_value
    string    属性值。
  data.value.code
    string    编码
  data.value.has_related_physical_table
    boolean    是否存在关联物理表。
  data.value.has_related_logic_table
    boolean    是否存在关联逻辑实体。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "value": {
      "alias": null,
      "approval_info": {
        "approval_status": "APPROVED",
        "approval_time": "2022-08-25T10:55:41+08:00",
        "approval_type": null,
        "approver": "abc",
        "biz_id": "1012314146584301568",
        "biz_info": null,
        "biz_info_obj": null,
        "biz_status": "PUBLISHED",
        "biz_type": null,
        "biz_version": 0,
        "create_by": null,
        "directory_path": null,
        "email": null,
        "id": "1012314318533988352",
        "l1": null,
        "l2": null,
        "l3": null,
        "msg": "Fast Approval OK.",
        "name_ch": null,
        "name_en": null,
        "submit_time": "2022-08-25T10:55:41+08:00",
        "tenant_id": null
      },
      "attributes": [
        {
          "alias": "",
          "create_by": "abc",
          "create_time": "2022-08-25T10:55:00+08:00",
          "data_type": "STRING",
          "data_type_extend": "",
          "description": "",
          "domain_type": "STRING",
          "extend_field": false,
          "id": "1012314146626244608",
          "is_foreign_key": false,
          "is_partition_key": false,
          "is_primary_key": true,
          "name_ch": "主键",
          "name_en": "id",
          "not_null": true,
          "obs_location": null,
          "ordinal": 1,
          "quality_infos": [
            {
              "data_quality_id": 3
            }
          ],
          "self_defined_fields": [],
          "stand_row_id": null,
          "stand_row_name": null,
          "table_model_id": null,
          "update_by": "abc",
          "update_time": "2022-08-25T10:55:00+08:00"
        },
        {
          "alias": "",
          "create_by": "abc",
          "create_time": "2022-08-25T10:55:00+08:00",
          "data_type": "STRING",
          "data_type_extend": "",
          "description": "",
          "domain_type": "STRING",
          "extend_field": false,
          "id": "1012314146626244609",
          "is_foreign_key": false,
          "is_partition_key": false,
          "is_primary_key": false,
          "name_ch": "名称",
          "name_en": "name",
          "not_null": false,
          "obs_location": null,
          "ordinal": 2,
          "quality_infos": [
            {
              "data_quality_id": 3
            }
          ],
          "self_defined_fields": [],
          "stand_row_id": null,
          "stand_row_name": null,
          "table_model_id": null,
          "update_by": "abc",
          "update_time": "2022-08-25T10:55:00+08:00"
        },
        {
          "alias": "",
          "create_by": "abc",
          "create_time": "2022-08-25T10:55:00+08:00",
          "data_type": "STRING",
          "data_type_extend": "",
          "description": "",
          "domain_type": "STRING",
          "extend_field": false,
          "id": "1012314146592690176",
          "is_foreign_key": false,
          "is_partition_key": false,
          "is_primary_key": false,
          "name_ch": "年龄",
          "name_en": "age",
          "not_null": false,
          "obs_location": null,
          "ordinal": 3,
          "quality_infos": [
            {
              "data_quality_id": 3
            }
          ],
          "self_defined_fields": [],
          "stand_row_id": null,
          "stand_row_name": null,
          "table_model_id": null,
          "update_by": "abc",
          "update_time": "2022-08-25T10:55:00+08:00"
        }
      ],
      "biz_catalog_id": "1012306178602041344",
      "business_asset": "UPDATE_SUCCESS",
      "catalog_path": "工厂/人员管理/人员档案",
      "configs": "{}",
      "create_by": "abc",
      "create_time": "2022-08-25T10:55:00+08:00",
      "data_format": "Parquet",
      "data_quality": "CREATE_SUCCESS",
      "db_name": "ctz_test",
      "description": "无",
      "dirty_out_database": "",
      "dirty_out_prefix": "",
      "dirty_out_suffix": "",
      "dirty_out_switch": false,
      "distribute": null,
      "distribute_column": null,
      "dlf_task_id": null,
      "dw_id": "2c9080f07b03db8d017b198a4a20002f",
      "dw_name": null,
      "dw_type": "DLI",
      "extend_info": "{\"dirtyOutDatabase\":\"\",\"dirtyOutPrefix\":\"\",\"dirtyOutSuffix\":\"\",\"dirtyOutSwitch\":\"false\"}",
      "id": "1012314146584301568",
      "is_partition": false,
      "l1": "工厂",
      "l1_id": "1012305751919689728",
      "l2": "人员管理",
      "l2_id": "1012306048792526848",
      "l3": "人员档案",
      "l3_id": "1012306178602041344",
      "logic_tb_guid": "1ab1a58b-9412-4901-bb80-4ccaaa0580e4",
      "logic_tb_id": null,
      "logic_tb_name": "staff_info",
      "mappings": [
        {
          "name": "test_mapping"
        }
      ],
      "meta_data_link": "UPDATE_FAILED",
      "model": {
        "name": "test",
        "type": "THIRD_NF"
      },
      "model_id": "873242752312385536",
      "new_biz": null,
      "obs_bucket": null,
      "obs_location": null,
      "owner": "",
      "parent_table_code": null,
      "parent_table_id": null,
      "parent_table_name": null,
      "partition_conf": null,
      "physical_table": "CREATE_SUCCESS",
      "quality_id": "1012314332484304897",
      "quality_owner": null,
      "queue_name": "default",
      "relations": [
        {
          "name": "test_relation"
        }
      ],
      "reversed": null,
      "schema": "",
      "self_defined_fields": null,
      "status": "PUBLISHED",
      "summary_status": "SUMMARY_FAILED",
      "table_type": "MANAGED",
      "tb_guid": null,
      "tb_id": "NativeTable-2c9080f07b03db8d017b198a4a20002f-ctz_test-staff_info",
      "tb_name": "staff_info",
      "technical_asset": "CREATE_FAILED",
      "update_by": "abc",
      "update_time": "2022-08-25T10:55:45+08:00",
      "use_recently_partition": false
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
