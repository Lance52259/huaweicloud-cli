# ListAllTables

从信息架构中查询多种类型的表信息，包括逻辑实体、物理表、维度表、事实表、汇总表。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/design/all-tables`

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
  --biz_type_list
    required    array<string>    query    查询的表类型，必填。
    枚举值：
      - TABLE_MODEL_LOGIC: 逻辑实体
      - TABLE_MODEL: 物理表
      - DIMENSION_LOGIC_TABLE: 维度表
      - FACT_LOGIC_TABLE: 事实表
      - AGGREGATION_LOGIC_TABLE: 汇总表
  --begin_time
    optional    string    query    时间过滤左边界，与end_time一起使用，只支持时间范围过滤，单边过滤无效。格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --biz_catalog_id
    optional    string    query    所属的业务分层的ID。
  --biz_catalog_id_list
    optional    array<string>    query    所属主题的ID列表，ID字符串。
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

1. 执行 `hcloud DataArtsStudio ListAllTables --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ListAllTables --skeleton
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
    "biz_catalog_id_list": [
      "value1"
    ],
    "biz_type_list": [
      "value1"
    ],
    "create_by": "value",
    "end_time": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "status": "value",
    "sync_key": [
      "value1"
    ],
    "sync_status": "value"
  }
}
```

```bash
hcloud DataArtsStudio ListAllTables --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.value.total
    integer    总量。
  data.value.records.[N].id
    string    l1的ID，ID字符串。
  data.value.records.[N].name
    string    l1名称。
  data.value.records.[N].tb_logic_guid
    string    表发布后对应的逻辑实体guid。
  data.value.records.[N].quality_id
    string    质量ID。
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
  data.value.records.[N].tb_guid
    string    表发布后对应的物理表guid。
  data.value.records.[N].code
    string    编码。
  data.value.records.[N].create_by
    string    创建人。
  data.value.records.[N].tenant_id
    string    租户ID。
  data.value.records.[N].description
    string    描述。
  data.value.records.[N].status
    string    实体的发布状态，只读，创建和更新时无需填写。
    枚举值：
      - DRAFT: 草稿
      - PUBLISH_DEVELOPING: 发布待审核
      - PUBLISHED: 已发布
      - OFFLINE_DEVELOPING: 下线待审核
      - OFFLINE: 已下线
      - REJECT: 已驳回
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
  data.value.records.[N].create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.records.[N].update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.records.[N].db_name
    string    数据库名。
  data.value.records.[N].dw_type
    string    数据连接类型，对应表所在的数仓类型，取值可以为DLI、DWS、MRS_HIVE、POSTGRESQL、MRS_SPARK、CLICKHOUSE、MYSQL、ORACLE和DORIS等。
  data.value.records.[N].queue_name
    string    dli数据连接执行sql所需的队列，数据连接类型为DLI时必须。
  data.value.records.[N].schema
    string    DWS类型需要。
  data.value.records.[N].l1
    string    主题域分组中文名，只读，创建和更新时无需填写。
  data.value.records.[N].l2
    string    主题域中文名，只读，创建和更新时无需填写。
  data.value.records.[N].l3
    string    业务对象中文名，只读，创建和更新时无需填写。
  data.value.records.[N].l1_id
    string    主题域分组ID，只读，ID字符串。
  data.value.records.[N].l2_id
    string    主题域ID，只读，创建和更新时无需填写。
  data.value.records.[N].l3_id
    string    业务对象ID，只读，ID字符串。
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
  data.value.records.[N].standard_count
    string    标准数量，只读，ID字符串。
  data.value.records.[N].alias
    string    别名。
  data.value.records.[N].api_id
    string    汇总表API ID。
  data.value.records.[N].workspace_id
    string    工作空间ID。
  data.value.records.[N].workspace_name
    string    工作空间名称。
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
          "api_id": "string",
          "biz_type": "TABLE_MODE",
          "business_asset": "CREATE_SUCCESS",
          "code": "string",
          "create_by": "string",
          "create_time": "string",
          "data_quality": "CREATE_SUCCESS",
          "db_name": "string",
          "description": "string",
          "dev_physical_table": "CREATE_SUCCESS",
          "dev_version": "string",
          "dev_version_name": "string",
          "dirty_out_database": "string",
          "dirty_out_prefix": "string",
          "dirty_out_suffix": "string",
          "dirty_out_switch": true,
          "dlf_task": "CREATE_SUCCESS",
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
          "partition_conf": "string",
          "physical_table": "CREATE_SUCCESS",
          "prod_version": "string",
          "prod_version_name": "string",
          "publish_to_dlm": "CREATE_SUCCESS",
          "quality_id": "string",
          "queue_name": "string",
          "reversed": true,
          "schema": "string",
          "standard_count": "string",
          "status": "PUBLISHED",
          "summary_status": "CREATE_SUCCESS",
          "tb_guid": "string",
          "tb_logic_guid": "string",
          "technical_asset": "CREATE_SUCCESS",
          "tenant_id": "string",
          "update_time": "string",
          "workspace_id": "string",
          "workspace_name": "string"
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
