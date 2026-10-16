# ListBizMetrics

通过名称、创建者、修改时间分页查找业务指标信息。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/design/biz-metrics`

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
  --begin_time
    optional    string    query    时间过滤左边界，与end_time一起使用，只支持时间范围过滤，单边过滤无效。格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --biz_catalog_id
    optional    string    query    所属的业务分层的ID。
  --create_by
    optional    string    query    按创建者查询。
  --end_time
    optional    string    query    时间过滤右边界，与begin_time一起使用只支持时间范围过滤，单边过滤无效。格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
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

1. 执行 `hcloud DataArtsStudio ListBizMetrics --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ListBizMetrics --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "begin_time": "value",
    "biz_catalog_id": "value",
    "create_by": "value",
    "end_time": "value",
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
hcloud DataArtsStudio ListBizMetrics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.value.total
    integer    总量。
  data.value.records.[N].id
    string    编码，更新时必填，创建时为空，ID字符串。
  data.value.records.[N].name
    string    指标名称。
  data.value.records.[N].code
    string    指标编码，只读。
  data.value.records.[N].name_alias
    string    指标别名。
  data.value.records.[N].biz_type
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
  data.value.records.[N].status
    string    实体的发布状态，只读，创建和更新时无需填写。
    枚举值：
      - DRAFT: 草稿
      - PUBLISH_DEVELOPING: 发布待审核
      - PUBLISHED: 已发布
      - OFFLINE_DEVELOPING: 下线待审核
      - OFFLINE: 已下线
      - REJECT: 已驳回
  data.value.records.[N].biz_catalog_id
    string    归属的流程架构的ID，ID字符串。
  data.value.records.[N].biz_catalog_path
    string    归属的流程架构路径，只读。
  data.value.records.[N].create_by
    string    创建人，只读。
  data.value.records.[N].update_by
    string    更新人，只读。
  data.value.records.[N].data_origin
    string    数据来源。
  data.value.records.[N].unit
    string    计量单位。
  data.value.records.[N].time_filters
    string    统计周期(时间限定)。
  data.value.records.[N].dimensions
    string    统计维度。
  data.value.records.[N].general_filters
    string    统计口径和修饰词。
  data.value.records.[N].interval_type
    string    刷新频率。
    枚举值：
      - MINUTE: 每分钟
      - HOUR: 每小时
      - DAY: 每天
      - WEEK: 每周
      - MONTH: 每月
      - YEAR: 每年
      - REAL_TIME: 实时
      - HALF_HOUR: 每半小时
      - QUART: 每15分钟
      - DOUBLE_WEEK: 每两周
      - HALF_YEAR: 每半年
      - HALF_DAY: 每半天
  data.value.records.[N].apply_scenario
    string    应用场景。
  data.value.records.[N].technical_metric
    string    关联技术指标，ID字符串。
  data.value.records.[N].technical_metric_name
    string    关联技术指标名称，只读。
  data.value.records.[N].technical_metric_type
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
  data.value.records.[N].measure
    string    度量对象。
  data.value.records.[N].owner
    string    指标责任人。
  data.value.records.[N].owner_department
    string    指标管理部门。
  data.value.records.[N].destination
    string    设置目的。
  data.value.records.[N].guid
    string    资产同步后的guid，只读。
  data.value.records.[N].definition
    string    指标定义。
  data.value.records.[N].expression
    string    计算公式。
  data.value.records.[N].remark
    string    备注。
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
  data.value.records.[N].biz_metric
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
  data.value.records.[N].self_defined_fields.[N].fd_name_ch
    string    自定义项中文名。
  data.value.records.[N].self_defined_fields.[N].fd_name_en
    string    自定义项英文名。
  data.value.records.[N].self_defined_fields.[N].not_null
    boolean    是否必填。
  data.value.records.[N].self_defined_fields.[N].fd_value
    string    属性值。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "value": {
      "records": [
        {
          "apply_scenario": "",
          "biz_catalog_id": "1029701703198519304",
          "code": "ZB000000",
          "data_origin": "",
          "definition": "example",
          "destination": "example",
          "dimensions": "公司",
          "expression": "a+b+c",
          "general_filters": "example",
          "id": "1036590187955851264",
          "interval_type": "DAY",
          "measure": "",
          "name": "业务指标实例",
          "name_alias": "bizMetricDemo",
          "owner": "tester",
          "owner_department": "testDep",
          "remark": "example",
          "technical_metric": 1036590187955851745,
          "time_filters": "天",
          "unit": ""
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
