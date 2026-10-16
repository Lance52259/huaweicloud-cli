# ListDiagnosisReports

查询实例诊断报告列表。

- 云服务：RocketMQ（RocketMQ）
- 接口版本：v2
- 请求方式：`GET /v2/{{engine}}/{{project_id}}/instances/{{instance_id}}/diagnosis`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --engine
    required    string    path    **参数解释**：
    引擎。
    **约束限制**：
    不涉及。
    **取值范围**：
    - rocketmq：RocketMQ消息引擎。
    - reliability：RocketMQ消息引擎别称。
    **默认取值**：
    不涉及。
  --instance_id
    required    string    path    **参数解释**：
    实例ID。获取方法如下：调用“查询所有实例列表”接口，从响应体中获取实例ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --limit
    optional    integer    query    **参数解释**：
    查询数量。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --offset
    optional    integer    query    **参数解释**：
    偏移量，表示从此偏移量开始查询。
    **约束限制**：
    不涉及。
    **取值范围**：
    大于等于0。
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud RocketMQ ListDiagnosisReports --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RocketMQ ListDiagnosisReports --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "engine": "value",
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud RocketMQ ListDiagnosisReports --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  diagnosis_report_list.[N].report_id
    string    **参数解释**：
    报告ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  diagnosis_report_list.[N].group_name
    string    **参数解释**：
    消费组名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  diagnosis_report_list.[N].consumer_nums
    integer    **参数解释**：
    消费者数量。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  diagnosis_report_list.[N].status
    string    **参数解释**：
    状态。
    **约束限制**：
    不涉及。
    **取值范围**：
    - diagnosing：诊断中。
    - failed：诊断失败。
    - deleted：手动删除。
    - finished：诊断完成。
    - normal：诊断结果正常。
    - abnormal：诊断结果异常。
    **默认取值**：
    不涉及。
  diagnosis_report_list.[N].created_at
    string    **参数解释**：
    创建时间。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  diagnosis_report_list.[N].abnormal_item_sum
    integer    **参数解释**：
    异常项数量。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  diagnosis_report_list.[N].faulted_node_sum
    integer    **参数解释**：
    异常节点数量。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  total_num
    integer    **参数解释**：
    报告数量。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "diagnosis_report_list": {
    "abnormal_item_sum": 0,
    "consumer_nums": 1,
    "created_at": "2025-05-28 11:25:58.477",
    "faulted_node_sum": 0,
    "group_name": "test",
    "report_id": "b00a070e-75e0-4463-b53e-fbc29dcff951",
    "status": "finished"
  },
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
