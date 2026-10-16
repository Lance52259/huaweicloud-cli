# ShowOpsEvaluationTaskChartsLabelsDistribution

该接口用于统计评估任务中自定义标签的分布情况，支持文本标签和布尔标签的分类统计，适用于数据特征分析和标签管理的场景。
        适用场景：
        - 分析评估数据中标签的分布特征和规律。
        - 自定义标签的使用频率和覆盖范围。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/ops/evaluation-tasks/{{task_id}}/charts/tag-distribution`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --task_id
    required    string    path    **参数解释：**
    评估任务的唯一标识符ID。该ID用于在API路径中精确定位特定的评估任务资源。
    **约束限制：**
    字符串长度为0-100。
    **取值范围：**
    0-100字符。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud AgentArts ShowOpsEvaluationTaskChartsLabelsDistribution --cli-profile=profileName --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.[N].tag_id
    string    标签ID。
  data.[N].tag_name
    string    标签名称。
  data.[N].tag_type
    string    标签类型。
  data.[N].item_list.[N].value
    string    标签值。
  data.[N].item_list.[N].count
    integer    出现次数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "body": {
    "data": [
      {
        "item_list": [
          {
            "count": 2,
            "value": "wwww1"
          },
          {
            "count": 1,
            "value": "aaaa"
          }
        ],
        "tag_id": "a64cd819-6f91-4568-9f2f-57ef9562ab7b",
        "tag_name": "文本标签",
        "tag_type": "free_text"
      },
      {
        "item_list": [
          {
            "count": 1,
            "value": "Y"
          }
        ],
        "tag_id": "029e992b-604f-4aa4-9a74-d2d6995cc089",
        "tag_name": "布尔标签",
        "tag_type": "boolean"
      },
      {
        "item_list": [
          {
            "count": 1,
            "value": "aaaa"
          },
          {
            "count": 2,
            "value": "wwww1"
          }
        ],
        "tag_id": "a64cd819-6f91-4568-9f2f-57ef9562ab7b1",
        "tag_name": "文本标签",
        "tag_type": "free_text"
      }
    ]
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
