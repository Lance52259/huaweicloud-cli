# ListMessageDiagnosisReports

查询消息积压诊断报告列表

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/kafka/instances/{{instance_id}}/message-diagnosis-tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --limit
    optional    integer    query    查询返回记录的数量限制
  --offset
    optional    integer    query    偏移量，表示查询该偏移量后面的记录
```

## 请求示例

```bash
hcloud Kafka ListMessageDiagnosisReports --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  report_list.[N].report_id
    string    诊断报告ID
  report_list.[N].status
    string    消息积压诊断任务状态。
    - diagnosing：诊断中
    - failed：诊断失败
    - deleted：手动删除
    - finished：诊断完成
    - normal：诊断结果正常
    - abnormal：诊断结果异常
  report_list.[N].begin_time
    string    诊断任务开始时间
  report_list.[N].end_time
    string    诊断任务结束时间
  report_list.[N].group_name
    string    该次诊断任务诊断的消费组名称
  report_list.[N].topic_name
    string    该次诊断任务诊断的Topic名称
  report_list.[N].accumulated_partitions
    integer    该次诊断任务发现的存在消息堆积的分区数
  total_num
    integer    诊断报告总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "report_list": [
    {
      "accumulated_partitions": 3,
      "begin_time": "2022-11-11T10:00:00.000Z",
      "end_time": "2022-11-11T10:00:00.000Z",
      "group_name": "group-test",
      "report_id": "89b202d5-1f34-4a89-af9d-698496d0b7b1",
      "status": "diagnosing",
      "topic_name": "topic-test"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
