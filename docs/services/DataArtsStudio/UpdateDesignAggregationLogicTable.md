# UpdateDesignAggregationLogicTable

更新汇总表。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`PUT /v2/{{project_id}}/design/aggregation-logic-tables`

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
  --db_name
    required    string    body    汇总表所在的数据库名。
  --dw_id
    required    string    body    汇总表所在的数据连接ID，为32位十六进制数字。
  --dw_type
    required    string    body    数据连接类型，对应表所在的数仓类型，取值可以为DLI、DWS、MRS_HIVE、POSTGRESQL、MRS_SPARK、CLICKHOUSE、MYSQL、ORACLE和DORIS等。
  --l3_id
    required    string    body    汇总表所属主题的ID，必填，ID字符串。
  --owner
    required    string    body    汇总表的资产责任人。
  --tb_logic_name
    required    string    body    汇总表的中文名，用于展示使用。
  --tb_name
    required    string    body    汇总表英文名称，对应实际的物理表名。
  --alias
    optional    string    body    别名。
  --api_id
    optional    string    body    API ID。
  --apply_bg
    optional    string    body    适用bg。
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
  --compression
    optional    string    body    DWS数据压缩等级，列压缩等级为no/low/middle/high，行压缩等级为no/yes。
    枚举值：
      - "NO": 不压缩
      - "YES": 压缩
      - "LOW": 低等级压缩
      - "MIDDLE": 中等级压缩
      - "HIGH": 高等级压缩
  --configs
    optional    string    body    其他配置。
  --create_by
    optional    string    body    汇总表的创建人，只读，创建和更新时无需填写。
  --create_time
    optional    string    body    创建时间，只读，创建和更新时无需填写。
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
  --description
    optional    string    body    汇总表描述信息。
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
  --dimension_group
    optional    string    body    颗粒度ID。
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
  --dlf_task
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
  --dlf_task_id
    optional    string    body    DLF作业ID。
  --dw_name
    optional    string    body    数据连接名称，只读，创建和更新时无需填写。
  --env_type
    optional    string    body    开发生产环境类型。
    枚举值：
      - INVALID_TYPE: 无效环境
      - DEV_TYPE: 开发环境
      - PROD_TYPE: 生产环境
      - DEV_PROD_TYPE: 开发生产环境
  --group_code
    optional    string    body    颗粒度编码，只读。
  --group_name
    optional    string    body    颗粒度名称，只读。
  --id
    optional    string    body    汇总表的唯一系统ID，更新时必填，创建时不须填写，ID字符串。
  --l1
    optional    string    body    主题域分组中文名，只读，创建和更新时无需填写。
  --l1_id
    optional    string    body    主题域分组ID，只读，创建和更新时无需填写，ID字符串。
  --l2
    optional    string    body    主题域中文名，只读，创建和更新时无需填写。
  --l2_id
    optional    string    body    主题域ID，只读，创建和更新时无需填写。
  --l3
    optional    string    body    业务对象中文名，只读，创建和更新时无需填写。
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
  --model_id
    optional    string    body    所属模型ID，ID字符串。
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
  --obs_location
    optional    string    body    外表路径。
  --partition_conf
    optional    string    body    分区表达式。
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
  --pre_combine_field
    optional    string    body    版本字段。
  --prod_version
    optional    string    body    生产环境版本，ID字符串。
  --prod_version_name
    optional    string    body    生产环境版本名称
  --publish_to_dlm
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
  --quality_id
    optional    string    body    质量ID，ID字符串。
  --queue_name
    optional    string    body    dli数据连接执行sql所需的队列，数据连接类型为DLI时必须填写。
  --reversed
    optional    boolean    body    是否是逆向的，只读。
  --schema
    optional    string    body    汇总表所在的Schema名，DWS类型必须填写。
  --secret_type
    optional    string    body    密级类型。
    枚举值：
      - PUBLIC: 公开
      - SECRET: 秘密
      - CONFIDENTIAL: 机密
      - SUPER_SECRET: 绝密
  --self_defined_fields.[N].fd_name_ch
    optional    string    body    自定义项中文名。
  --self_defined_fields.[N].fd_name_en
    optional    string    body    自定义项英文名。
  --self_defined_fields.[N].fd_value
    optional    string    body    属性值。
  --self_defined_fields.[N].not_null
    optional    boolean    body    是否必填。
  --sql
    optional    string    body    汇总表绑定的SQL。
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
  --table_attributes.[N].aggregation_logic_table_id
    optional    string    body    所属汇总表ID，ID字符串。
  --table_attributes.[N].alias
    optional    string    body    别名。
  --table_attributes.[N].attribute_type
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
  --table_attributes.[N].data_type
    optional    string    body    字段类型。
  --table_attributes.[N].data_type_extend
    optional    string    body    数据类型扩展字段。
  --table_attributes.[N].description
    optional    string    body    描述。
  --table_attributes.[N].domain_type
    optional    string    body    字段类型所属域。
    枚举值：
      - NUMBER: 数字类型
      - STRING: 字符类型
      - DATETIME: 日期类型
      - BLOB: 大对象(BLOB)
      - OTHER: 其它类型
  --table_attributes.[N].id
    optional    string    body    编码，ID字符串。
  --table_attributes.[N].is_partition_key
    optional    boolean    body    是否分区键。
  --table_attributes.[N].is_primary_key
    optional    boolean    body    是否主键。
  --table_attributes.[N].name_ch
    optional    string    body    业务属性。
  --table_attributes.[N].name_en
    optional    string    body    字段名。
  --table_attributes.[N].not_null
    optional    boolean    body    是否不为空。
  --table_attributes.[N].ordinal
    optional    integer    body    序号。
  --table_attributes.[N].quality_infos.[N].alert_conf
    optional    string    body    告警配置。
  --table_attributes.[N].quality_infos.[N].attr_id
    optional    string    body    属性ID，只读，ID字符串。
  --table_attributes.[N].quality_infos.[N].biz_type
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
  --table_attributes.[N].quality_infos.[N].create_by
    optional    string    body    创建人，只读。
  --table_attributes.[N].quality_infos.[N].create_time
    optional    string    body    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --table_attributes.[N].quality_infos.[N].data_quality_id
    optional    string    body    质量ID，ID字符串。
  --table_attributes.[N].quality_infos.[N].data_quality_name
    optional    string    body    质量名称。
  --table_attributes.[N].quality_infos.[N].expression
    optional    string    body    正则相关校验规则中正则配置。
  --table_attributes.[N].quality_infos.[N].extend_info
    optional    string    body    扩展信息。
  --table_attributes.[N].quality_infos.[N].from_standard
    optional    boolean    body    是否来源于数据标准质量配置，只读。
  --table_attributes.[N].quality_infos.[N].id
    optional    string    body    编码ID，ID字符串。
  --table_attributes.[N].quality_infos.[N].result_description
    optional    string    body    结果说明。
  --table_attributes.[N].quality_infos.[N].show_control
    optional    integer    body    是否要显示正则表达式。
  --table_attributes.[N].quality_infos.[N].table_id
    optional    string    body    表ID，只读，ID字符串。
  --table_attributes.[N].quality_infos.[N].update_by
    optional    string    body    更新人，只读。
  --table_attributes.[N].quality_infos.[N].update_time
    optional    string    body    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --table_attributes.[N].ref_id
    optional    string    body    属性关联对象的id
  --table_attributes.[N].ref_name_ch
    optional    string    body    属性关联对象的中文名
  --table_attributes.[N].ref_name_en
    optional    string    body    属性关联对象的英文名
  --table_attributes.[N].secrecy_levels.[N].create_by
    optional    string    body    创建人。
  --table_attributes.[N].secrecy_levels.[N].create_time
    optional    string    body    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --table_attributes.[N].secrecy_levels.[N].description
    optional    string    body    密级描述。
  --table_attributes.[N].secrecy_levels.[N].id
    optional    string    body    密级ID，ID字符串。
  --table_attributes.[N].secrecy_levels.[N].name
    optional    string    body    密级名。
  --table_attributes.[N].secrecy_levels.[N].new_biz.biz_id
    optional    string    body    业务ID，ID字符串。
  --table_attributes.[N].secrecy_levels.[N].new_biz.biz_info
    optional    string    body    业务对象信息。
  --table_attributes.[N].secrecy_levels.[N].new_biz.biz_type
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
  --table_attributes.[N].secrecy_levels.[N].new_biz.biz_version
    optional    integer    body    业务版本，只读。
  --table_attributes.[N].secrecy_levels.[N].new_biz.create_time
    optional    string    body    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --table_attributes.[N].secrecy_levels.[N].new_biz.id
    optional    string    body    ID信息，ID字符串。
  --table_attributes.[N].secrecy_levels.[N].new_biz.status
    optional    string    body    实体的发布状态，只读，创建和更新时无需填写。
    枚举值：
      - DRAFT: 草稿
      - PUBLISH_DEVELOPING: 发布待审核
      - PUBLISHED: 已发布
      - OFFLINE_DEVELOPING: 下线待审核
      - OFFLINE: 已下线
      - REJECT: 已驳回
  --table_attributes.[N].secrecy_levels.[N].new_biz.update_time
    optional    string    body    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --table_attributes.[N].secrecy_levels.[N].slevel
    optional    integer    body    密级等级。
  --table_attributes.[N].secrecy_levels.[N].update_by
    optional    string    body    更新人。
  --table_attributes.[N].secrecy_levels.[N].update_time
    optional    string    body    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --table_attributes.[N].secrecy_levels.[N].uuid
    optional    string    body    数据安全主键。
  --table_attributes.[N].stand_row_id
    optional    string    body    关联的数据标准的ID，ID字符串。
  --table_attributes.[N].stand_row_name
    optional    string    body    关联的数据标准名称，只读。
  --table_type
    optional    string    body    表类型。
  --table_version
    optional    integer    body    为2时，表示汇总表是汇总生成的，只读。
  --tb_guid
    optional    string    body    表发布后，创建的数据目录技术资产guid，只读，创建和更新时无需填写。
  --tb_id
    optional    string    body    汇总表创建的表ID，是服务内部ID，只读，创建和更新时无需填写
  --tb_logic_guid
    optional    string    body    表发布后，创建的数据目录业务资产guid，只读，创建和更新时无需填写。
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
  --time_period.aggregation_logic_table_id
    optional    string    body    所属汇总表ID，ID字符串。
  --time_period.alias
    optional    string    body    别名。
  --time_period.attribute_type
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
  --time_period.data_type
    optional    string    body    字段类型。
  --time_period.data_type_extend
    optional    string    body    数据类型扩展字段。
  --time_period.description
    optional    string    body    描述。
  --time_period.domain_type
    optional    string    body    字段类型所属域。
    枚举值：
      - NUMBER: 数字类型
      - STRING: 字符类型
      - DATETIME: 日期类型
      - BLOB: 大对象(BLOB)
      - OTHER: 其它类型
  --time_period.id
    optional    string    body    编码，ID字符串。
  --time_period.is_partition_key
    optional    boolean    body    是否分区键。
  --time_period.is_primary_key
    optional    boolean    body    是否主键。
  --time_period.name_ch
    optional    string    body    业务属性。
  --time_period.name_en
    optional    string    body    字段名。
  --time_period.not_null
    optional    boolean    body    是否不为空。
  --time_period.ordinal
    optional    integer    body    序号。
  --time_period.quality_infos.[N].alert_conf
    optional    string    body    告警配置。
  --time_period.quality_infos.[N].attr_id
    optional    string    body    属性ID，只读，ID字符串。
  --time_period.quality_infos.[N].biz_type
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
  --time_period.quality_infos.[N].create_by
    optional    string    body    创建人，只读。
  --time_period.quality_infos.[N].create_time
    optional    string    body    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --time_period.quality_infos.[N].data_quality_id
    optional    string    body    质量ID，ID字符串。
  --time_period.quality_infos.[N].data_quality_name
    optional    string    body    质量名称。
  --time_period.quality_infos.[N].expression
    optional    string    body    正则相关校验规则中正则配置。
  --time_period.quality_infos.[N].extend_info
    optional    string    body    扩展信息。
  --time_period.quality_infos.[N].from_standard
    optional    boolean    body    是否来源于数据标准质量配置，只读。
  --time_period.quality_infos.[N].id
    optional    string    body    编码ID，ID字符串。
  --time_period.quality_infos.[N].result_description
    optional    string    body    结果说明。
  --time_period.quality_infos.[N].show_control
    optional    integer    body    是否要显示正则表达式。
  --time_period.quality_infos.[N].table_id
    optional    string    body    表ID，只读，ID字符串。
  --time_period.quality_infos.[N].update_by
    optional    string    body    更新人，只读。
  --time_period.quality_infos.[N].update_time
    optional    string    body    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --time_period.ref_id
    optional    string    body    属性关联对象的id
  --time_period.ref_name_ch
    optional    string    body    属性关联对象的中文名
  --time_period.ref_name_en
    optional    string    body    属性关联对象的英文名
  --time_period.secrecy_levels.[N].create_by
    optional    string    body    创建人。
  --time_period.secrecy_levels.[N].create_time
    optional    string    body    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --time_period.secrecy_levels.[N].description
    optional    string    body    密级描述。
  --time_period.secrecy_levels.[N].id
    optional    string    body    密级ID，ID字符串。
  --time_period.secrecy_levels.[N].name
    optional    string    body    密级名。
  --time_period.secrecy_levels.[N].new_biz.biz_id
    optional    string    body    业务ID，ID字符串。
  --time_period.secrecy_levels.[N].new_biz.biz_info
    optional    string    body    业务对象信息。
  --time_period.secrecy_levels.[N].new_biz.biz_type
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
  --time_period.secrecy_levels.[N].new_biz.biz_version
    optional    integer    body    业务版本，只读。
  --time_period.secrecy_levels.[N].new_biz.create_time
    optional    string    body    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --time_period.secrecy_levels.[N].new_biz.id
    optional    string    body    ID信息，ID字符串。
  --time_period.secrecy_levels.[N].new_biz.status
    optional    string    body    实体的发布状态，只读，创建和更新时无需填写。
    枚举值：
      - DRAFT: 草稿
      - PUBLISH_DEVELOPING: 发布待审核
      - PUBLISHED: 已发布
      - OFFLINE_DEVELOPING: 下线待审核
      - OFFLINE: 已下线
      - REJECT: 已驳回
  --time_period.secrecy_levels.[N].new_biz.update_time
    optional    string    body    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --time_period.secrecy_levels.[N].slevel
    optional    integer    body    密级等级。
  --time_period.secrecy_levels.[N].update_by
    optional    string    body    更新人。
  --time_period.secrecy_levels.[N].update_time
    optional    string    body    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --time_period.secrecy_levels.[N].uuid
    optional    string    body    数据安全主键。
  --time_period.stand_row_id
    optional    string    body    关联的数据标准的ID，ID字符串。
  --time_period.stand_row_name
    optional    string    body    关联的数据标准名称，只读。
  --update_time
    optional    string    body    更新时间，只读，创建和更新时无需填写。
```

## 请求示例

1. 执行 `hcloud DataArtsStudio UpdateDesignAggregationLogicTable --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio UpdateDesignAggregationLogicTable --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "alias": "value",
    "api_id": "value",
    "apply_bg": "value",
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
    "business_asset": "value",
    "compression": "value",
    "configs": "value",
    "create_by": "value",
    "create_time": "value",
    "data_quality": "value",
    "db_name": "value",
    "description": "value",
    "dev_physical_table": "value",
    "dev_version": "value",
    "dev_version_name": "value",
    "dimension_group": "value",
    "dirty_out_database": "value",
    "dirty_out_prefix": "value",
    "dirty_out_suffix": "value",
    "dirty_out_switch": true,
    "distribute": "value",
    "distribute_column": "value",
    "dlf_task": "value",
    "dlf_task_id": "value",
    "dw_id": "value",
    "dw_name": "value",
    "dw_type": "value",
    "env_type": "value",
    "group_code": "value",
    "group_name": "value",
    "id": "value",
    "l1": "value",
    "l1_id": "value",
    "l2": "value",
    "l2_id": "value",
    "l3": "value",
    "l3_id": "value",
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
    "obs_location": "value",
    "owner": "value",
    "partition_conf": "value",
    "physical_table": "value",
    "pre_combine_field": "value",
    "prod_version": "value",
    "prod_version_name": "value",
    "publish_to_dlm": "value",
    "quality_id": "value",
    "queue_name": "value",
    "reversed": true,
    "schema": "value",
    "secret_type": "value",
    "self_defined_fields": [
      {
        "fd_name_ch": "value",
        "fd_name_en": "value",
        "fd_value": "value",
        "not_null": true
      }
    ],
    "sql": "value",
    "status": "value",
    "summary_status": "value",
    "table_attributes": [
      {
        "aggregation_logic_table_id": "value",
        "alias": "value",
        "attribute_type": "value",
        "data_type": "value",
        "data_type_extend": "value",
        "description": "value",
        "domain_type": "value",
        "id": "value",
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
        "ref_id": "value",
        "ref_name_ch": "value",
        "ref_name_en": "value",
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
        "stand_row_id": "value",
        "stand_row_name": "value"
      }
    ],
    "table_type": "value",
    "table_version": 1,
    "tb_guid": "value",
    "tb_id": "value",
    "tb_logic_guid": "value",
    "tb_logic_name": "value",
    "tb_name": "value",
    "technical_asset": "value",
    "time_period": {
      "aggregation_logic_table_id": "value",
      "alias": "value",
      "attribute_type": "value",
      "data_type": "value",
      "data_type_extend": "value",
      "description": "value",
      "domain_type": "value",
      "id": "value",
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
      "ref_id": "value",
      "ref_name_ch": "value",
      "ref_name_en": "value",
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
      "stand_row_id": "value",
      "stand_row_name": "value"
    },
    "update_time": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio UpdateDesignAggregationLogicTable --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data
    object    返回的数据信息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {}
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
