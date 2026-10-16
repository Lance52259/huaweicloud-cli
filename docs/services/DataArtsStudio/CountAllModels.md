# CountAllModels

关系建模页面，外层的统计信息。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/design/models/statistic`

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
```

## 请求示例

```bash
hcloud DataArtsStudio CountAllModels --cli-profile=profileName --project_id=value --workspace=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.value.frequent.[N].biz_type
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
  data.value.frequent.[N].level
    string    数据治理分层。
    枚举值：
      - SDI: 贴源数据层
      - DWI: 数据整合层
      - DWR: 数据报告层
      - DM:  数据集市层
  data.value.frequent.[N].db
    integer    数据库。
  data.value.frequent.[N].tb
    integer    数据表。
  data.value.frequent.[N].tb_published
    integer    已发布的数据表。
  data.value.frequent.[N].fd
    integer    字段。
  data.value.frequent.[N].fd_published
    integer    已发布的字段。
  data.value.frequent.[N].st
    number    标准覆盖率。
  data.value.frequent.[N].st_published
    number    已发布的标准覆盖率。
  data.value.frequent.[N].model.id
    string    编号，ID字符串。
  data.value.frequent.[N].model.name
    string    工作区名字。
  data.value.frequent.[N].model.description
    string    描述。
  data.value.frequent.[N].model.is_physical
    boolean    是否为物理表。
  data.value.frequent.[N].model.frequent
    boolean    是否为常用。
  data.value.frequent.[N].model.top
    boolean    分层治理。
  data.value.frequent.[N].model.level
    string    数据治理分层。
    枚举值：
      - SDI: 贴源数据层
      - DWI: 数据整合层
      - DWR: 数据报告层
      - DM:  数据集市层
  data.value.frequent.[N].model.dw_type
    string    数据连接类型，对应表所在的数仓类型，取值可以为DLI、DWS、MRS_HIVE、POSTGRESQL、MRS_SPARK、CLICKHOUSE、MYSQL、ORACLE和DORIS等。
  data.value.frequent.[N].model.create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.frequent.[N].model.update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.frequent.[N].model.create_by
    string    创建人。
  data.value.frequent.[N].model.update_by
    string    更新人。
  data.value.frequent.[N].model.type
    string    工作区类型枚举。
    枚举值：
      - THIRD_NF: 关系建模
      - DIMENSION: 维度建模
  data.value.frequent.[N].model.biz_catalog_ids
    string    关联的业务分层的ID列表 {"l1Ids":[],"l2Ids":[],"l3Ids":[]}。
  data.value.frequent.[N].model.databases.[N]
    array<string>    数据库名称数组。
  data.value.frequent.[N].model.table_model_prefix
    string    模型校验前缀，长度不超过100，数字字母下划线组成，字母开头
  data.value.top.[N].biz_type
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
  data.value.top.[N].level
    string    数据治理分层。
    枚举值：
      - SDI: 贴源数据层
      - DWI: 数据整合层
      - DWR: 数据报告层
      - DM:  数据集市层
  data.value.top.[N].db
    integer    数据库。
  data.value.top.[N].tb
    integer    数据表。
  data.value.top.[N].tb_published
    integer    已发布的数据表。
  data.value.top.[N].fd
    integer    字段。
  data.value.top.[N].fd_published
    integer    已发布的字段。
  data.value.top.[N].st
    number    标准覆盖率。
  data.value.top.[N].st_published
    number    已发布的标准覆盖率。
  data.value.top.[N].model.id
    string    编号，ID字符串。
  data.value.top.[N].model.name
    string    工作区名字。
  data.value.top.[N].model.description
    string    描述。
  data.value.top.[N].model.is_physical
    boolean    是否为物理表。
  data.value.top.[N].model.frequent
    boolean    是否为常用。
  data.value.top.[N].model.top
    boolean    分层治理。
  data.value.top.[N].model.level
    string    数据治理分层。
    枚举值：
      - SDI: 贴源数据层
      - DWI: 数据整合层
      - DWR: 数据报告层
      - DM:  数据集市层
  data.value.top.[N].model.dw_type
    string    数据连接类型，对应表所在的数仓类型，取值可以为DLI、DWS、MRS_HIVE、POSTGRESQL、MRS_SPARK、CLICKHOUSE、MYSQL、ORACLE和DORIS等。
  data.value.top.[N].model.create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.top.[N].model.update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.top.[N].model.create_by
    string    创建人。
  data.value.top.[N].model.update_by
    string    更新人。
  data.value.top.[N].model.type
    string    工作区类型枚举。
    枚举值：
      - THIRD_NF: 关系建模
      - DIMENSION: 维度建模
  data.value.top.[N].model.biz_catalog_ids
    string    关联的业务分层的ID列表 {"l1Ids":[],"l2Ids":[],"l3Ids":[]}。
  data.value.top.[N].model.databases.[N]
    array<string>    数据库名称数组。
  data.value.top.[N].model.table_model_prefix
    string    模型校验前缀，长度不超过100，数字字母下划线组成，字母开头
  data.value.logic.[N].biz_type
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
  data.value.logic.[N].level
    string    数据治理分层。
    枚举值：
      - SDI: 贴源数据层
      - DWI: 数据整合层
      - DWR: 数据报告层
      - DM:  数据集市层
  data.value.logic.[N].db
    integer    数据库。
  data.value.logic.[N].tb
    integer    数据表。
  data.value.logic.[N].tb_published
    integer    已发布的数据表。
  data.value.logic.[N].fd
    integer    字段。
  data.value.logic.[N].fd_published
    integer    已发布的字段。
  data.value.logic.[N].st
    number    标准覆盖率。
  data.value.logic.[N].st_published
    number    已发布的标准覆盖率。
  data.value.logic.[N].model.id
    string    编号，ID字符串。
  data.value.logic.[N].model.name
    string    工作区名字。
  data.value.logic.[N].model.description
    string    描述。
  data.value.logic.[N].model.is_physical
    boolean    是否为物理表。
  data.value.logic.[N].model.frequent
    boolean    是否为常用。
  data.value.logic.[N].model.top
    boolean    分层治理。
  data.value.logic.[N].model.level
    string    数据治理分层。
    枚举值：
      - SDI: 贴源数据层
      - DWI: 数据整合层
      - DWR: 数据报告层
      - DM:  数据集市层
  data.value.logic.[N].model.dw_type
    string    数据连接类型，对应表所在的数仓类型，取值可以为DLI、DWS、MRS_HIVE、POSTGRESQL、MRS_SPARK、CLICKHOUSE、MYSQL、ORACLE和DORIS等。
  data.value.logic.[N].model.create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.logic.[N].model.update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.logic.[N].model.create_by
    string    创建人。
  data.value.logic.[N].model.update_by
    string    更新人。
  data.value.logic.[N].model.type
    string    工作区类型枚举。
    枚举值：
      - THIRD_NF: 关系建模
      - DIMENSION: 维度建模
  data.value.logic.[N].model.biz_catalog_ids
    string    关联的业务分层的ID列表 {"l1Ids":[],"l2Ids":[],"l3Ids":[]}。
  data.value.logic.[N].model.databases.[N]
    array<string>    数据库名称数组。
  data.value.logic.[N].model.table_model_prefix
    string    模型校验前缀，长度不超过100，数字字母下划线组成，字母开头
  data.value.physical.[N].biz_type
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
  data.value.physical.[N].level
    string    数据治理分层。
    枚举值：
      - SDI: 贴源数据层
      - DWI: 数据整合层
      - DWR: 数据报告层
      - DM:  数据集市层
  data.value.physical.[N].db
    integer    数据库。
  data.value.physical.[N].tb
    integer    数据表。
  data.value.physical.[N].tb_published
    integer    已发布的数据表。
  data.value.physical.[N].fd
    integer    字段。
  data.value.physical.[N].fd_published
    integer    已发布的字段。
  data.value.physical.[N].st
    number    标准覆盖率。
  data.value.physical.[N].st_published
    number    已发布的标准覆盖率。
  data.value.physical.[N].model.id
    string    编号，ID字符串。
  data.value.physical.[N].model.name
    string    工作区名字。
  data.value.physical.[N].model.description
    string    描述。
  data.value.physical.[N].model.is_physical
    boolean    是否为物理表。
  data.value.physical.[N].model.frequent
    boolean    是否为常用。
  data.value.physical.[N].model.top
    boolean    分层治理。
  data.value.physical.[N].model.level
    string    数据治理分层。
    枚举值：
      - SDI: 贴源数据层
      - DWI: 数据整合层
      - DWR: 数据报告层
      - DM:  数据集市层
  data.value.physical.[N].model.dw_type
    string    数据连接类型，对应表所在的数仓类型，取值可以为DLI、DWS、MRS_HIVE、POSTGRESQL、MRS_SPARK、CLICKHOUSE、MYSQL、ORACLE和DORIS等。
  data.value.physical.[N].model.create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.physical.[N].model.update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.physical.[N].model.create_by
    string    创建人。
  data.value.physical.[N].model.update_by
    string    更新人。
  data.value.physical.[N].model.type
    string    工作区类型枚举。
    枚举值：
      - THIRD_NF: 关系建模
      - DIMENSION: 维度建模
  data.value.physical.[N].model.biz_catalog_ids
    string    关联的业务分层的ID列表 {"l1Ids":[],"l2Ids":[],"l3Ids":[]}。
  data.value.physical.[N].model.databases.[N]
    array<string>    数据库名称数组。
  data.value.physical.[N].model.table_model_prefix
    string    模型校验前缀，长度不超过100，数字字母下划线组成，字母开头
  data.value.dwr.biz_type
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
  data.value.dwr.level
    string    数据治理分层。
    枚举值：
      - SDI: 贴源数据层
      - DWI: 数据整合层
      - DWR: 数据报告层
      - DM:  数据集市层
  data.value.dwr.db
    integer    数据库。
  data.value.dwr.tb
    integer    数据表。
  data.value.dwr.tb_published
    integer    已发布的数据表。
  data.value.dwr.fd
    integer    字段。
  data.value.dwr.fd_published
    integer    已发布的字段。
  data.value.dwr.st
    number    标准覆盖率。
  data.value.dwr.st_published
    number    已发布的标准覆盖率。
  data.value.dwr.model.id
    string    编号，ID字符串。
  data.value.dwr.model.name
    string    工作区名字。
  data.value.dwr.model.description
    string    描述。
  data.value.dwr.model.is_physical
    boolean    是否为物理表。
  data.value.dwr.model.frequent
    boolean    是否为常用。
  data.value.dwr.model.top
    boolean    分层治理。
  data.value.dwr.model.level
    string    数据治理分层。
    枚举值：
      - SDI: 贴源数据层
      - DWI: 数据整合层
      - DWR: 数据报告层
      - DM:  数据集市层
  data.value.dwr.model.dw_type
    string    数据连接类型，对应表所在的数仓类型，取值可以为DLI、DWS、MRS_HIVE、POSTGRESQL、MRS_SPARK、CLICKHOUSE、MYSQL、ORACLE和DORIS等。
  data.value.dwr.model.create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.dwr.model.update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.dwr.model.create_by
    string    创建人。
  data.value.dwr.model.update_by
    string    更新人。
  data.value.dwr.model.type
    string    工作区类型枚举。
    枚举值：
      - THIRD_NF: 关系建模
      - DIMENSION: 维度建模
  data.value.dwr.model.biz_catalog_ids
    string    关联的业务分层的ID列表 {"l1Ids":[],"l2Ids":[],"l3Ids":[]}。
  data.value.dwr.model.databases.[N]
    array<string>    数据库名称数组。
  data.value.dwr.model.table_model_prefix
    string    模型校验前缀，长度不超过100，数字字母下划线组成，字母开头
  data.value.dm.biz_type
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
  data.value.dm.level
    string    数据治理分层。
    枚举值：
      - SDI: 贴源数据层
      - DWI: 数据整合层
      - DWR: 数据报告层
      - DM:  数据集市层
  data.value.dm.db
    integer    数据库。
  data.value.dm.tb
    integer    数据表。
  data.value.dm.tb_published
    integer    已发布的数据表。
  data.value.dm.fd
    integer    字段。
  data.value.dm.fd_published
    integer    已发布的字段。
  data.value.dm.st
    number    标准覆盖率。
  data.value.dm.st_published
    number    已发布的标准覆盖率。
  data.value.dm.model.id
    string    编号，ID字符串。
  data.value.dm.model.name
    string    工作区名字。
  data.value.dm.model.description
    string    描述。
  data.value.dm.model.is_physical
    boolean    是否为物理表。
  data.value.dm.model.frequent
    boolean    是否为常用。
  data.value.dm.model.top
    boolean    分层治理。
  data.value.dm.model.level
    string    数据治理分层。
    枚举值：
      - SDI: 贴源数据层
      - DWI: 数据整合层
      - DWR: 数据报告层
      - DM:  数据集市层
  data.value.dm.model.dw_type
    string    数据连接类型，对应表所在的数仓类型，取值可以为DLI、DWS、MRS_HIVE、POSTGRESQL、MRS_SPARK、CLICKHOUSE、MYSQL、ORACLE和DORIS等。
  data.value.dm.model.create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.dm.model.update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.dm.model.create_by
    string    创建人。
  data.value.dm.model.update_by
    string    更新人。
  data.value.dm.model.type
    string    工作区类型枚举。
    枚举值：
      - THIRD_NF: 关系建模
      - DIMENSION: 维度建模
  data.value.dm.model.biz_catalog_ids
    string    关联的业务分层的ID列表 {"l1Ids":[],"l2Ids":[],"l3Ids":[]}。
  data.value.dm.model.databases.[N]
    array<string>    数据库名称数组。
  data.value.dm.model.table_model_prefix
    string    模型校验前缀，长度不超过100，数字字母下划线组成，字母开头
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "value": {
      "dm": {
        "biz_type": "TABLE_MODE",
        "db": 0,
        "fd": 0,
        "fd_published": 0,
        "level": "SDI",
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
        "st": 0,
        "st_published": 0,
        "tb": 0,
        "tb_published": 0
      },
      "dwr": {
        "biz_type": "TABLE_MODE",
        "db": 0,
        "fd": 0,
        "fd_published": 0,
        "level": "SDI",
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
        "st": 0,
        "st_published": 0,
        "tb": 0,
        "tb_published": 0
      },
      "frequent": [
        {
          "biz_type": "TABLE_MODE",
          "db": 0,
          "fd": 0,
          "fd_published": 0,
          "level": "SDI",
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
          "st": 0,
          "st_published": 0,
          "tb": 0,
          "tb_published": 0
        }
      ],
      "logic": [
        {
          "biz_type": "TABLE_MODE",
          "db": 0,
          "fd": 0,
          "fd_published": 0,
          "level": "SDI",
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
          "st": 0,
          "st_published": 0,
          "tb": 0,
          "tb_published": 0
        }
      ],
      "physical": [
        {
          "biz_type": "TABLE_MODE",
          "db": 0,
          "fd": 0,
          "fd_published": 0,
          "level": "SDI",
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
          "st": 0,
          "st_published": 0,
          "tb": 0,
          "tb_published": 0
        }
      ],
      "top": [
        {
          "biz_type": "TABLE_MODE",
          "db": 0,
          "fd": 0,
          "fd_published": 0,
          "level": "SDI",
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
          "st": 0,
          "st_published": 0,
          "tb": 0,
          "tb_published": 0
        }
      ]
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
