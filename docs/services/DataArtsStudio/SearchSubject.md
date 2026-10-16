# SearchSubject

通过名称（支持模糊查询）、创建者、责任人、状态、修改时间分页查找主题。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/design/subjects`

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
  --parent_id
    optional    string    query    父目录ID，根节点没有此ID，空值为所有，-1为根节点下节点。填写String类型替代Long类型。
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

1. 执行 `hcloud DataArtsStudio SearchSubject --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio SearchSubject --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "begin_time": "value",
    "create_by": "value",
    "end_time": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "owner": "value",
    "parent_id": "value",
    "status": "value"
  }
}
```

```bash
hcloud DataArtsStudio SearchSubject --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.value.total
    integer    总量。
  data.value.records.[N].name_ch
    string    中文名称。
  data.value.records.[N].name_en
    string    英文名称。
  data.value.records.[N].description
    string    描述信息。
  data.value.records.[N].qualified_name
    string    对象标识。
  data.value.records.[N].guid
    string    guid，自动生成。
  data.value.records.[N].code
    string    编码。
  data.value.records.[N].alias
    string    别名。
  data.value.records.[N].status
    string    实体的发布状态，只读，创建和更新时无需填写。
    枚举值：
      - DRAFT: 草稿
      - PUBLISH_DEVELOPING: 发布待审核
      - PUBLISHED: 已发布
      - OFFLINE_DEVELOPING: 下线待审核
      - OFFLINE: 已下线
      - REJECT: 已驳回
  data.value.records.[N].permission
    integer    -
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
  data.value.records.[N].data_owner
    string    数据owner。
  data.value.records.[N].data_owner_list
    string    数据所有者集合。
  data.value.records.[N].data_department
    string    数据域。
  data.value.records.[N].path
    string    路径信息。
  data.value.records.[N].level
    integer    层级信息。
  data.value.records.[N].ordinal
    integer    序号。
  data.value.records.[N].owner
    string    责任人
  data.value.records.[N].parent_id
    integer    父目录ID，木有则为根目录，ID字符串。
  data.value.records.[N].swap_order_id
    integer    同层排序，目标节点的ID，ID字符串。
  data.value.records.[N].id
    string    主题ID，ID字符串。
  data.value.records.[N].qualified_id
    string    认证ID，自动生成
  data.value.records.[N].create_by
    string    创建人
  data.value.records.[N].update_by
    string    更新人
  data.value.records.[N].create_time
    string    创建时间
  data.value.records.[N].update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.records.[N].children_num
    integer    拥有子流程的数量，不包括子流程的子流程，前端不传。
  data.value.records.[N].self_defined_fields.[N].fd_name_ch
    string    自定义项中文名。
  data.value.records.[N].self_defined_fields.[N].fd_name_en
    string    自定义项英文名。
  data.value.records.[N].self_defined_fields.[N].not_null
    boolean    是否必填。
  data.value.records.[N].self_defined_fields.[N].fd_value
    string    属性值。
  data.value.records.[N].relations.[N].id
    string    编码，ID字符串。
  data.value.records.[N].relations.[N].source_table_id
    string    源表ID，ID字符串。
  data.value.records.[N].relations.[N].target_table_id
    string    目标表ID，ID字符串。
  data.value.records.[N].relations.[N].name
    string    关系名称。
  data.value.records.[N].relations.[N].source_table_name
    string    源表名称。
  data.value.records.[N].relations.[N].target_table_name
    string    目的表名称。
  data.value.records.[N].relations.[N].role
    string    角色。
  data.value.records.[N].relations.[N].tenant_id
    string    租户ID。
  data.value.records.[N].relations.[N].source_type
    string    关系类型，只读。
    枚举值：
      - ONE: 表示每条子（父）逻辑实体数据在父（子）逻辑实体中有且只有一条数据与之对应。
      - ZERO_OR_ONE: 表示每条子（父）逻辑实体数据在父（子）逻辑实体中最多有一条数据与之对应。
      - ZERO_OR_N: 表示每条子（父）逻辑实体数据在父（子）逻辑实体中可能有多条数据与之对应。
      - ONE_OR_N: 表示每条子（父）逻辑实体数据在父（子）逻辑实体中至少有一条数据与之对应。
  data.value.records.[N].relations.[N].target_type
    string    关系类型，只读。
    枚举值：
      - ONE: 表示每条子（父）逻辑实体数据在父（子）逻辑实体中有且只有一条数据与之对应。
      - ZERO_OR_ONE: 表示每条子（父）逻辑实体数据在父（子）逻辑实体中最多有一条数据与之对应。
      - ZERO_OR_N: 表示每条子（父）逻辑实体数据在父（子）逻辑实体中可能有多条数据与之对应。
      - ONE_OR_N: 表示每条子（父）逻辑实体数据在父（子）逻辑实体中至少有一条数据与之对应。
  data.value.records.[N].relations.[N].create_by
    string    创建人。
  data.value.records.[N].relations.[N].update_by
    string    更新人。
  data.value.records.[N].relations.[N].create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.records.[N].relations.[N].update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.records.[N].relations.[N].mappings.[N].id
    string    编码，ID字符串。
  data.value.records.[N].relations.[N].mappings.[N].relation_id
    string    关系ID，ID字符串。
  data.value.records.[N].relations.[N].mappings.[N].source_field_id
    string    源字段ID，ID字符串。
  data.value.records.[N].relations.[N].mappings.[N].target_field_id
    string    目标字段ID，ID字符串。
  data.value.records.[N].relations.[N].mappings.[N].source_field_name
    string    源表名称。
  data.value.records.[N].relations.[N].mappings.[N].target_field_name
    string    目的表名称。
  data.value.records.[N].relations.[N].mappings.[N].create_by
    string    创建人。
  data.value.records.[N].relations.[N].mappings.[N].update_by
    string    更新人。
  data.value.records.[N].relations.[N].mappings.[N].create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.records.[N].relations.[N].mappings.[N].update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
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
          "children": [
            null
          ],
          "children_num": 0,
          "code": "string",
          "create_by": "string",
          "create_time": "string",
          "data_department": "string",
          "data_owner": "string",
          "data_owner_list": "string",
          "description": "string",
          "guid": "string",
          "id": "string",
          "level": 0,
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
          "ordinal": 0,
          "owner": "string",
          "parent_id": 0,
          "path": "string",
          "permission": 0,
          "qualified_id": "string",
          "qualified_name": "string",
          "relations": [
            {
              "create_by": "string",
              "create_time": "string",
              "id": "string",
              "mappings": [
                {
                  "create_by": "string",
                  "create_time": "string",
                  "id": "string",
                  "relation_id": "string",
                  "source_field_id": "string",
                  "source_field_name": "string",
                  "target_field_id": "string",
                  "target_field_name": "string",
                  "update_by": "string",
                  "update_time": "string"
                }
              ],
              "name": "string",
              "role": "string",
              "source_table_id": "string",
              "source_table_name": "string",
              "source_type": "ONE",
              "target_table_id": "string",
              "target_table_name": "string",
              "target_type": "ONE",
              "tenant_id": "string",
              "update_by": "string",
              "update_time": "string"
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
          "status": "PUBLISHED",
          "swap_order_id": 0,
          "update_by": "string",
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
### 错误响应示例（HTTP 404）

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
