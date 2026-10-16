# ShowResDatasourceWorkDetail

查询指定数据源下离线任务的结果。其中包括数据格式，数据检测、数据探索及效果评估的内容。

- 云服务：RES（RES）
- 接口版本：v1
- 请求方式：`GET /v2.0/{{project_id}}/workspaces/{{workspace_id}}/data-sources/{{resource_id}}/detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --resource_id
    required    string    path    资源id。
  --workspace_id
    required    string    path    工作空间id。
  --type
    required    string    query    任务类型：
    - DATA_STRUCT，数据结构
    - DATA_INSPECTION，数据检测
    - DATA_EXPLORATION，数据探索
```

## 请求示例

```bash
hcloud RES ShowResDatasourceWorkDetail --cli-profile=profileName --project_id=value --resource_id=value --workspace_id=value --type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_count.empty
    boolean    为空。
  data_struct.behaviors.positive_behaviors.[N].behavior_type
    string    行为类型。
  data_struct.behaviors.positive_behaviors.[N].weight
    integer    行为权重。
  data_struct.behaviors.positive_behaviors.[N].other_uses.[N]
    array<string>    其他用途。
  data_struct.behaviors.negative_behaviors.[N].behavior_type
    string    行为类型。
  data_struct.behaviors.negative_behaviors.[N].weight
    integer    行为权重。
  data_struct.behaviors.negative_behaviors.[N].other_uses.[N]
    array<string>    其他用途。
  data_struct.item_attrs.[N].data_type
    string    数据类型。
  data_struct.item_attrs.[N].name
    string    物品。
  data_struct.item_attrs.[N].other_uses.[N]
    array<string>    其他用途。
  data_struct.user_attrs.[N].data_type
    string    数据类型。
  data_struct.user_attrs.[N].name
    string    用户名称。
  data_struct.user_dynamic_attr.user_interested_attrs.name
    string    名称。
  data_struct.user_dynamic_attr.user_interested_attrs.data_type
    string    数据类型。
  data_struct.user_dynamic_attr.user_interested_attrs.other_uses.[N]
    array<string>    其他用途。
  data_struct.user_dynamic_attr.user_interested_action_type.name
    string    名称。
  data_struct.user_dynamic_attr.user_interested_action_type.data_type
    string    数据类型。
  data_struct.user_dynamic_attr.user_interested_action_type.other_uses.[N]
    array<string>    其他用途。
  error_samples.[N].source
    string    检测源描述。
  error_samples.[N].count
    integer    此错误共计次数。
  error_samples.[N].msg
    string    错误数据和错误提示消息。
  inspect_result.[N].type
    string    数据类型。
  inspect_result.[N].count_num
    integer    条目数。
  inspect_result.[N].multiplicity
    number    重复读。
  inspect_result.[N].legal_rate
    number    合法率。
  is_success
    boolean    是否成功。
  message
    string    返回消息。
  legal_rate
    number    合法率(请求类型为DATA_INSPECTION时返回)。
  inspect_rst_generated_time
    string    检测结果生成时间(请求类型为DATA_INSPECTION时返回)。
  final_report.generated_time
    string    报告生成时间。
  final_report.wide_table_num
    integer    宽表条目数，行为数据去重以后的数目。
  final_report.user_complete_degree
    number    用户齐全度，一条行为中的用户是否在产生这条行为的时候拥有画像。
  final_report.item_complete_degree
    number    物品齐全度，一条行为中的物品是否在这条行为产生的时候拥有画像。
  final_report.bhv_count.{*}
    integer    行为次数统计。
  final_report.user_long_feature_report.[N].avg
    number    平均值。
  final_report.user_long_feature_report.[N].min
    number    最小值。
  final_report.user_long_feature_report.[N].max
    number    最大值。
  final_report.user_long_feature_report.[N].median
    number    中位数。
  final_report.user_long_feature_report.[N].percents_agg
    string    百分位统计。
  final_report.user_long_feature_report.[N].name
    string    特征名。
  final_report.user_long_feature_report.[N].data_type
    string    特征类型。
  final_report.user_float_feature_report.[N].avg
    number    平均值。
  final_report.user_float_feature_report.[N].min
    number    最小值。
  final_report.user_float_feature_report.[N].max
    number    最大值。
  final_report.user_float_feature_report.[N].median
    number    中位数。
  final_report.user_float_feature_report.[N].percents_agg
    string    百分位统计。
  final_report.user_float_feature_report.[N].name
    string    特征名。
  final_report.user_float_feature_report.[N].data_type
    string    特征类型。
  final_report.user_str_feature_report.[N].name
    string    特征名。
  final_report.user_str_feature_report.[N].data_type
    string    特征类型。
  final_report.user_str_feature_report.[N].str_count.{*}
    integer    离散类型特征出现次数统计。
  final_report.user_strArray_feature_report.[N].name
    string    特征名。
  final_report.user_strArray_feature_report.[N].data_type
    string    特征类型。
  final_report.user_strArray_feature_report.[N].str_count.{*}
    integer    离散类型特征出现次数统计。
  final_report.item_long_feature_report.[N].avg
    number    平均值。
  final_report.item_long_feature_report.[N].min
    number    最小值。
  final_report.item_long_feature_report.[N].max
    number    最大值。
  final_report.item_long_feature_report.[N].median
    number    中位数。
  final_report.item_long_feature_report.[N].percents_agg
    string    百分位统计。
  final_report.item_long_feature_report.[N].name
    string    特征名。
  final_report.item_long_feature_report.[N].data_type
    string    特征类型。
  final_report.item_float_feature_report.[N].avg
    number    平均值。
  final_report.item_float_feature_report.[N].min
    number    最小值。
  final_report.item_float_feature_report.[N].max
    number    最大值。
  final_report.item_float_feature_report.[N].median
    number    中位数。
  final_report.item_float_feature_report.[N].percents_agg
    string    百分位统计。
  final_report.item_float_feature_report.[N].name
    string    特征名。
  final_report.item_float_feature_report.[N].data_type
    string    特征类型。
  final_report.item_str_feature_report.[N].name
    string    特征名。
  final_report.item_str_feature_report.[N].data_type
    string    特征类型。
  final_report.item_str_feature_report.[N].str_count.{*}
    integer    离散类型特征出现次数统计。
  final_report.item_strArray_feature_report.[N].name
    string    特征名。
  final_report.item_strArray_feature_report.[N].data_type
    string    特征类型。
  final_report.item_strArray_feature_report.[N].str_count.{*}
    integer    离散类型特征出现次数统计。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_sturct": {
    "behaviors": {
      "negative_behaviors": [
        {
          "behavior_type": "view",
          "weight": 0.1
        },
        {
          "behavior_type": "dislike",
          "weight": 0.8
        }
      ],
      "positive_behaviors": [
        {
          "behavior_type": "click",
          "weight": 0.3
        },
        {
          "behavior_type": "like",
          "weight": 0.8
        }
      ]
    },
    "item_attrs": [
      {
        "data_type": "strArray",
        "modify_able": false,
        "name": "author"
      },
      {
        "data_type": "string",
        "modify_able": false,
        "name": "category"
      },
      {
        "data_type": "long",
        "modify_able": false,
        "name": "expireTime"
      },
      {
        "data_type": "float",
        "modify_able": false,
        "name": "extend_float"
      },
      {
        "data_type": "long",
        "modify_able": false,
        "name": "extend_long"
      },
      {
        "data_type": "strArray",
        "modify_able": false,
        "name": "extend_strArray"
      },
      {
        "data_type": "string",
        "modify_able": false,
        "name": "extend_string"
      },
      {
        "data_type": "string",
        "modify_able": false,
        "name": "itemId"
      },
      {
        "data_type": "string",
        "modify_able": false,
        "name": "itemType"
      },
      {
        "data_type": "location",
        "modify_able": false,
        "name": "location"
      },
      {
        "data_type": "long",
        "modify_able": false,
        "name": "publishTime"
      },
      {
        "data_type": "long",
        "modify_able": false,
        "name": "score"
      },
      {
        "data_type": "long",
        "modify_able": false,
        "name": "status"
      },
      {
        "data_type": "strArray",
        "modify_able": false,
        "name": "tags"
      }
    ],
    "user_attrs": [
      {
        "data_type": "long",
        "modify_able": false,
        "name": "age"
      },
      {
        "data_type": "float",
        "modify_able": false,
        "name": "extend_float"
      },
      {
        "data_type": "long",
        "modify_able": false,
        "name": "extend_long"
      },
      {
        "data_type": "strArray",
        "modify_able": false,
        "name": "extend_strArray"
      },
      {
        "data_type": "string",
        "modify_able": false,
        "name": "extend_string"
      },
      {
        "data_type": "string",
        "modify_able": false,
        "name": "gender"
      },
      {
        "data_type": "location",
        "modify_able": false,
        "name": "location"
      },
      {
        "data_type": "strArray",
        "modify_able": false,
        "name": "tags"
      },
      {
        "data_type": "string",
        "modify_able": false,
        "name": "userId"
      }
    ]
  },
  "is_success": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
