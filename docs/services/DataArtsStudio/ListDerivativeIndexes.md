# ListDerivativeIndexes

通过中英文名称、创建者、审核人、状态、修改时间、l3Id分页查找衍生指标信息。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/design/derivative-indexs`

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
  --all_metrics
    optional    boolean    query    是否查询复合指标
  --approver
    optional    string    query    按审核人查询。
  --atomic_index_id
    optional    string    query    依据原子指标ID查维度属性，ID字符串。
  --begin_time
    optional    string    query    时间过滤左边界，与end_time一起使用，只支持时间范围过滤，单边过滤无效。格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --create_by
    optional    string    query    按创建者查询。
  --dimension_group
    optional    string    query    依据维度颗粒度查维度属性。
  --dimension_id
    optional    string    query    依据维度ID查维度属性，ID字符串。
  --dw_type
    optional    string    query    数据连接类型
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
  --status
    optional    string    query    业务状态。
    枚举值：
      - DRAFT: 草稿
      - PUBLISH_DEVELOPING: 发布待审批
      - PUBLISHED: 已发布
      - OFFLINE_DEVELOPING: 下线待审批
      - OFFLINE: 已下线
      - REJECT: 已驳回
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ListDerivativeIndexes --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ListDerivativeIndexes --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "all_metrics": true,
    "approver": "value",
    "atomic_index_id": "value",
    "begin_time": "value",
    "create_by": "value",
    "dimension_group": "value",
    "dimension_id": "value",
    "dw_type": "value",
    "end_time": "value",
    "l3_id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "status": "value"
  }
}
```

```bash
hcloud DataArtsStudio ListDerivativeIndexes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.value.records.[N].id
    string    编码，ID字符串。
  data.value.records.[N].name_en
    string    字段名。
  data.value.records.[N].name_ch
    string    中文名。
  data.value.records.[N].description
    string    描述，只读。
  data.value.records.[N].create_by
    string    创建人。
  data.value.records.[N].data_type
    string    字段类型。
  data.value.records.[N].l1_id
    string    主题域分组ID，只读，ID字符串。
  data.value.records.[N].l2_id
    string    主题域ID，只读，创建和更新时无需填写。
  data.value.records.[N].l3_id
    string    业务对象guid，ID字符串。
  data.value.records.[N].status
    string    实体的发布状态，只读，创建和更新时无需填写。
    枚举值：
      - DRAFT: 草稿
      - PUBLISH_DEVELOPING: 发布待审核
      - PUBLISHED: 已发布
      - OFFLINE_DEVELOPING: 下线待审核
      - OFFLINE: 已下线
      - REJECT: 已驳回
  data.value.records.[N].atomic_index_id
    string    原子指标ID，ID字符串。
  data.value.records.[N].time_condition_id
    string    时间限定ID，ID字符串。
  data.value.records.[N].time_field_id
    string    时间限定关联字段ID，ID字符串。
  data.value.records.[N].time_field_name
    string    时间限定关联字段名称，只读。
  data.value.records.[N].common_conditions.[N].name
    string    名称。
  data.value.records.[N].common_conditions.[N].field_ids.[N]
    array<string>    字段id信息，格式：table_id.field_id。
  data.value.records.[N].common_conditions.[N].field_names.[N]
    array<string>    字段名称信息，格式：表名称.字段名称。
  data.value.records.[N].common_conditions.[N].cal_exp
    string    计算表达式，形如'${table_id.column_id} > 1'，其中table_id表示引用字段所属表ID，column_id表示引用字段ID。
  data.value.records.[N].common_conditions.[N].cal_fn_ids.[N]
    array<string>    引用函数ID，ID字符串。
  data.value.records.[N].common_conditions.[N].front_configs
    string    前端表达式配置，用于前端数据恢复。
  data.value.records.[N].common_conditions.[N].id
    string    通用限定ID，只读，ID字符串。
  data.value.records.[N].dimension_groups.[N].group_id
    string    维度分组ID。
  data.value.records.[N].dimension_groups.[N].role
    string    维度角色。
  data.value.records.[N].dimension_groups.[N].dimension_id
    string    维度ID，ID字符串。
  data.value.records.[N].dimension_groups.[N].hierarchies_id
    string    维度层级ID，ID字符串。
  data.value.records.[N].dimension_groups.[N].ordinal
    integer    序号，只读。
  data.value.records.[N].dimension_groups.[N].group_name
    string    维度分组名称。
  data.value.records.[N].dimension_groups.[N].group_code
    string    维度分组编码。
  data.value.records.[N].dimension_groups.[N].biz_type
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
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].id
    string    编码，ID字符串。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].name
    string    层级名称。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].id
    string    编码，ID字符串。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].hierarchies_id
    string    层级ID，ID字符串。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr_id
    string    属性ID，ID字符串。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].level
    integer    层次。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr_name_en
    string    引用属性编码。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr_name_ch
    string    引用属性名称，只读。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attr_ids.[N]
    array<string>    详情属性ID，ID字符串。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attr_name_ens.[N]
    array<string>    详情属性英文。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attr_name_chs.[N]
    array<string>    详情属性中文，只读。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.id
    string    编码，ID字符串。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.dimension_id
    string    维度ID，只读，ID字符串。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.code_table_field_id
    string    码表属性ID，ID字符串。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.name_en
    string    字段名。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.name_ch
    string    业务属性。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.description
    string    描述。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.create_by
    string    创建人。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.data_type
    string    字段类型。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.domain_type
    string    字段类型所属域。
    枚举值：
      - NUMBER: 数字类型
      - STRING: 字符类型
      - DATETIME: 日期类型
      - BLOB: 大对象(BLOB)
      - OTHER: 其它类型
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.data_type_extend
    string    数据类型扩展字段。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.is_primary_key
    boolean    是否主键。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.is_biz_primary
    boolean    是否业务主键。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.is_partition_key
    boolean    是否分区。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.ordinal
    integer    序号。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.not_null
    boolean    是否不为空。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.stand_row_id
    string    关联的数据标准的ID，ID字符串。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.stand_row_name
    string    关联的数据标准名称，只读。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].id
    string    编码ID，ID字符串。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].table_id
    string    表ID，只读，ID字符串。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].attr_id
    string    属性ID，只读，ID字符串。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].biz_type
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
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].data_quality_id
    string    质量ID，ID字符串。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].show_control
    integer    是否要显示正则表达式。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].data_quality_name
    string    质量名称。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].alert_conf
    string    告警配置。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].expression
    string    正则相关校验规则中正则配置。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].extend_info
    string    扩展信息。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].from_standard
    boolean    是否来源于数据标准质量配置，只读。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].result_description
    string    结果说明。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].create_by
    string    创建人，只读。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].update_by
    string    更新人，只读。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.quality_infos.[N].update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].id
    string    密级ID，ID字符串。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].uuid
    string    数据安全主键。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].name
    string    密级名。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].slevel
    integer    密级等级。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].description
    string    密级描述。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].create_by
    string    创建人。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].update_by
    string    更新人。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.id
    string    ID信息，ID字符串。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.biz_type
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
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.biz_id
    string    业务ID，ID字符串。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.biz_info
    string    业务对象信息。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.status
    string    实体的发布状态，只读，创建和更新时无需填写。
    枚举值：
      - DRAFT: 草稿
      - PUBLISH_DEVELOPING: 发布待审核
      - PUBLISHED: 已发布
      - OFFLINE_DEVELOPING: 下线待审核
      - OFFLINE: 已下线
      - REJECT: 已驳回
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.biz_version
    integer    业务版本，只读。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.secrecy_levels.[N].new_biz.update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.status
    string    实体的发布状态，只读，创建和更新时无需填写。
    枚举值：
      - DRAFT: 草稿
      - PUBLISH_DEVELOPING: 发布待审核
      - PUBLISHED: 已发布
      - OFFLINE_DEVELOPING: 下线待审核
      - OFFLINE: 已下线
      - REJECT: 已驳回
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.alias
    string    别名
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.self_defined_fields.[N].fd_name_ch
    string    自定义项中文名。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.self_defined_fields.[N].fd_name_en
    string    自定义项英文名。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.self_defined_fields.[N].not_null
    boolean    是否必填。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].attr.self_defined_fields.[N].fd_value
    string    属性值。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].id
    string    编码，ID字符串。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].dimension_id
    string    维度ID，只读，ID字符串。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].code_table_field_id
    string    码表属性ID，ID字符串。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].name_en
    string    字段名。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].name_ch
    string    业务属性。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].description
    string    描述。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].create_by
    string    创建人。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].data_type
    string    字段类型。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].domain_type
    string    字段类型所属域。
    枚举值：
      - NUMBER: 数字类型
      - STRING: 字符类型
      - DATETIME: 日期类型
      - BLOB: 大对象(BLOB)
      - OTHER: 其它类型
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].data_type_extend
    string    数据类型扩展字段。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].is_primary_key
    boolean    是否主键。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].is_biz_primary
    boolean    是否业务主键。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].is_partition_key
    boolean    是否分区。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].ordinal
    integer    序号。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].not_null
    boolean    是否不为空。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].stand_row_id
    string    关联的数据标准的ID，ID字符串。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].stand_row_name
    string    关联的数据标准名称，只读。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].id
    string    编码ID，ID字符串。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].table_id
    string    表ID，只读，ID字符串。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].attr_id
    string    属性ID，只读，ID字符串。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].biz_type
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
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].data_quality_id
    string    质量ID，ID字符串。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].show_control
    integer    是否要显示正则表达式。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].data_quality_name
    string    质量名称。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].alert_conf
    string    告警配置。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].expression
    string    正则相关校验规则中正则配置。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].extend_info
    string    扩展信息。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].from_standard
    boolean    是否来源于数据标准质量配置，只读。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].result_description
    string    结果说明。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].create_by
    string    创建人，只读。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].update_by
    string    更新人，只读。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].quality_infos.[N].update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].id
    string    密级ID，ID字符串。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].uuid
    string    数据安全主键。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].name
    string    密级名。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].slevel
    integer    密级等级。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].description
    string    密级描述。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].create_by
    string    创建人。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].update_by
    string    更新人。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.id
    string    ID信息，ID字符串。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.biz_type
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
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.biz_id
    string    业务ID，ID字符串。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.biz_info
    string    业务对象信息。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.status
    string    实体的发布状态，只读，创建和更新时无需填写。
    枚举值：
      - DRAFT: 草稿
      - PUBLISH_DEVELOPING: 发布待审核
      - PUBLISHED: 已发布
      - OFFLINE_DEVELOPING: 下线待审核
      - OFFLINE: 已下线
      - REJECT: 已驳回
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.biz_version
    integer    业务版本，只读。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].secrecy_levels.[N].new_biz.update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].status
    string    实体的发布状态，只读，创建和更新时无需填写。
    枚举值：
      - DRAFT: 草稿
      - PUBLISH_DEVELOPING: 发布待审核
      - PUBLISHED: 已发布
      - OFFLINE_DEVELOPING: 下线待审核
      - OFFLINE: 已下线
      - REJECT: 已驳回
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].alias
    string    别名
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].self_defined_fields.[N].fd_name_ch
    string    自定义项中文名。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].self_defined_fields.[N].fd_name_en
    string    自定义项英文名。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].self_defined_fields.[N].not_null
    boolean    是否必填。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].attrs.[N].detail_attrs.[N].self_defined_fields.[N].fd_value
    string    属性值。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].create_by
    string    创建人。
  data.value.records.[N].dimension_groups.[N].hierarchies.[N].update_by
    string    更新人。
  data.value.records.[N].dimension_groups.[N].l1
    string    主题域分组中文名，只读，创建和更新时无需填写。
  data.value.records.[N].dimension_groups.[N].l2
    string    主题域中文名，只读，创建和更新时无需填写。
  data.value.records.[N].dimension_groups.[N].l3
    string    业务对象中文名，只读，创建和更新时无需填写。
  data.value.records.[N].dimension_groups.[N].l1_id
    string    主题域分组ID，只读，ID字符串。
  data.value.records.[N].dimension_groups.[N].l2_id
    string    主题域ID，只读，创建和更新时无需填写。
  data.value.records.[N].dimension_groups.[N].l3_id
    string    业务对象ID，只读，ID字符串。
  data.value.records.[N].dimension_groups.[N].dw_type
    string    数据连接类型。
  data.value.records.[N].dimension_groups.[N].id
    string    层级的ID，只读，ID字符串。
  data.value.records.[N].monitor.id
    string    编码，ID字符串。
  data.value.records.[N].monitor.other_metric_ids.[N]
    array<string>    其他指标ID，ID字符串。
  data.value.records.[N].monitor.other_metric_names.[N]
    array<string>    其他指标名称，只读。
  data.value.records.[N].monitor.other_compound_metric_ids.[N]
    array<string>    其他复合指标ID，ID字符串。
  data.value.records.[N].monitor.other_compound_metric_names.[N]
    array<string>    其他复合指标名称。
  data.value.records.[N].monitor.expression
    string    告警表达式。
  data.value.records.[N].monitor.metric_id
    string    挂载指ID，ID字符串。
  data.value.records.[N].monitor.front_configs
    string    前端表达式配置，用于前端数据恢复。
  data.value.records.[N].monitor.metric_type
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
  data.value.records.[N].atomic_index.id
    string    编码，ID字符串。
  data.value.records.[N].atomic_index.name_en
    string    原子指标英文名。
  data.value.records.[N].atomic_index.name_ch
    string    原子指标英文名。
  data.value.records.[N].atomic_index.description
    string    描述。
  data.value.records.[N].atomic_index.create_by
    string    创建人。
  data.value.records.[N].atomic_index.cal_exp
    string    计算表达式，形如'sum(${fact_column_id})'，其中fact_column_id表示引用事实表中的字段ID
  data.value.records.[N].atomic_index.cal_fn_ids.[N]
    array<string>    引用函数ID，ID字符串。
  data.value.records.[N].atomic_index.l1_id
    string    主题域分组ID，只读，ID字符串。
  data.value.records.[N].atomic_index.l2_id
    string    主题域ID，只读，创建和更新时无需填写。
  data.value.records.[N].atomic_index.l3_id
    string    业务对象guid，ID字符串。
  data.value.records.[N].atomic_index.table_id
    string    事实表ID，ID字符串。
  data.value.records.[N].atomic_index.tb_name
    string    事实表名称。
  data.value.records.[N].atomic_index.dw_type
    string    数据连接类型，对应表所在的数仓类型，取值可以为DLI、DWS、MRS_HIVE、POSTGRESQL、MRS_SPARK、CLICKHOUSE、MYSQL、ORACLE和DORIS等。
  data.value.records.[N].atomic_index.field_ids.[N]
    array<string>    字段ID信息，ID字符串。
  data.value.records.[N].atomic_index.field_names.[N]
    array<string>    字段名称信息。
  data.value.records.[N].atomic_index.status
    string    实体的发布状态，只读，创建和更新时无需填写。
    枚举值：
      - DRAFT: 草稿
      - PUBLISH_DEVELOPING: 发布待审核
      - PUBLISHED: 已发布
      - OFFLINE_DEVELOPING: 下线待审核
      - OFFLINE: 已下线
      - REJECT: 已驳回
  data.value.records.[N].atomic_index.biz_type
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
  data.value.records.[N].atomic_index.create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.records.[N].atomic_index.update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.records.[N].atomic_index.l1
    string    主题域分组中文名，只读，创建和更新时无需填写。
  data.value.records.[N].atomic_index.l2
    string    主题域中文名，只读，创建和更新时无需填写。
  data.value.records.[N].atomic_index.l3
    string    业务对象中文名，只读，创建和更新时无需填写。
  data.value.records.[N].atomic_index.approval_info.id
    string    审批单ID，ID字符串。
  data.value.records.[N].atomic_index.approval_info.tenant_id
    string    项目ID，获取方式参考接口路径参数“project_id”。
  data.value.records.[N].atomic_index.approval_info.name_ch
    string    业务中文名。
  data.value.records.[N].atomic_index.approval_info.name_en
    string    业务英文名。
  data.value.records.[N].atomic_index.approval_info.biz_id
    string    业务ID，ID字符串。
  data.value.records.[N].atomic_index.approval_info.biz_type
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
  data.value.records.[N].atomic_index.approval_info.biz_info
    string    序列化之后的业务详情，类型是string。
  data.value.records.[N].atomic_index.approval_info.biz_info_obj
    object    业务详情，类型是object。
  data.value.records.[N].atomic_index.approval_info.biz_version
    integer    业务版本。
  data.value.records.[N].atomic_index.approval_info.biz_status
    string    实体的发布状态，只读，创建和更新时无需填写。
    枚举值：
      - DRAFT: 草稿
      - PUBLISH_DEVELOPING: 发布待审核
      - PUBLISHED: 已发布
      - OFFLINE_DEVELOPING: 下线待审核
      - OFFLINE: 已下线
      - REJECT: 已驳回
  data.value.records.[N].atomic_index.approval_info.approval_status
    string    业务审批状态，只读。
    枚举值：
      - DEVELOPING: 审核中
      - APPROVED: 审核通过
      - REJECT: 审核驳回
      - WITHDREW: 审核撤销
  data.value.records.[N].atomic_index.approval_info.approval_type
    string    业务审核类型。
    枚举值：
      - PUBLISH: 发布
      - OFFLINE: 下线
  data.value.records.[N].atomic_index.approval_info.submit_time
    string    提交时间。
  data.value.records.[N].atomic_index.approval_info.create_by
    string    创建者。
  data.value.records.[N].atomic_index.approval_info.l1
    string    主题域分组中文名，只读，创建和更新时无需填写。
  data.value.records.[N].atomic_index.approval_info.l2
    string    主题域中文名，只读，创建和更新时无需填写。
  data.value.records.[N].atomic_index.approval_info.l3
    string    业务对象中文名，只读，创建和更新时无需填写。
  data.value.records.[N].atomic_index.approval_info.approval_time
    string    审核时间。
  data.value.records.[N].atomic_index.approval_info.approver
    string    审核人。
  data.value.records.[N].atomic_index.approval_info.email
    string    审核人邮箱。
  data.value.records.[N].atomic_index.approval_info.msg
    string    审核信息。
  data.value.records.[N].atomic_index.approval_info.directory_path
    string    目录树。
  data.value.records.[N].atomic_index.new_biz.id
    string    ID信息，ID字符串。
  data.value.records.[N].atomic_index.new_biz.biz_type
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
  data.value.records.[N].atomic_index.new_biz.biz_id
    string    业务ID，ID字符串。
  data.value.records.[N].atomic_index.new_biz.biz_info
    string    业务对象信息。
  data.value.records.[N].atomic_index.new_biz.status
    string    实体的发布状态，只读，创建和更新时无需填写。
    枚举值：
      - DRAFT: 草稿
      - PUBLISH_DEVELOPING: 发布待审核
      - PUBLISHED: 已发布
      - OFFLINE_DEVELOPING: 下线待审核
      - OFFLINE: 已下线
      - REJECT: 已驳回
  data.value.records.[N].atomic_index.new_biz.biz_version
    integer    业务版本，只读。
  data.value.records.[N].atomic_index.new_biz.create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.records.[N].atomic_index.new_biz.update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.records.[N].time_condition_name
    string    时间限定名称，只读。
  data.value.records.[N].create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.records.[N].update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.records.[N].l1
    string    主题域分组中文名，只读，创建和更新时无需填写。
  data.value.records.[N].l2
    string    主题域中文名，只读，创建和更新时无需填写。
  data.value.records.[N].l3
    string    业务对象中文名，只读，创建和更新时无需填写。
  data.value.records.[N].summary_table_id
    string    汇总表ID，只读，ID字符串。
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
  data.value.total
    integer    总数。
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
