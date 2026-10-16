# ListInspectionReport

查询巡检报告列表

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/batch-inspection/health-report-list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --datastore_type
    required    string    query    数据库类型。支持MySQL、TaurusDB、GaussDB、MariaDB。
  --end_at
    required    integer    query    结束时间（Unix timestamp），单位：毫秒。
  --start_at
    required    integer    query    开始时间（Unix timestamp），单位：毫秒。
  --asc
    optional    boolean    query    排序顺序（true:正序, false:逆序）
  --health_rank
    optional    string    query    健康等级
  --limit
    optional    integer    query    每页记录数
  --offset
    optional    integer    query    偏移量
  --sort_field
    optional    string    query    排序字段
```

## 请求示例

1. 执行 `hcloud DAS ListInspectionReport --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ListInspectionReport --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "asc": true,
    "datastore_type": "value",
    "end_at": 1,
    "health_rank": "value",
    "limit": 1,
    "offset": 1,
    "sort_field": "value",
    "start_at": 1
  }
}
```

```bash
hcloud DAS ListInspectionReport --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数
  batch_inspection_report_list.[N].task_id
    string    报告ID
  batch_inspection_report_list.[N].instance_id
    string    实例ID
  batch_inspection_report_list.[N].instance_name
    string    实例名称
  batch_inspection_report_list.[N].cpu
    integer    CPU大小
  batch_inspection_report_list.[N].mem
    integer    内存大小（单位:GB）
  batch_inspection_report_list.[N].disk_size
    integer    磁盘大小（单位:GB）
  batch_inspection_report_list.[N].create_at
    integer    诊断报告生成时间（Unix timestamp），单位：毫秒。
  batch_inspection_report_list.[N].start_at
    integer    诊断起始时间（Unix timestamp），单位：毫秒。
  batch_inspection_report_list.[N].end_at
    integer    诊断终止时间（Unix timestamp），单位：毫秒。
  batch_inspection_report_list.[N].health_rank
    string    健康等级
  batch_inspection_report_list.[N].score
    number    评分
  batch_inspection_report_list.[N].lost_points_detail_list.[N].risk_level
    string    风险等级
  batch_inspection_report_list.[N].lost_points_detail_list.[N].metric
    string    检查项
  batch_inspection_report_list.[N].lost_points_detail_list.[N].metric_value
    number    指标值
  batch_inspection_report_list.[N].lost_points_detail_list.[N].deducted_points
    number    扣分值
  batch_inspection_report_list.[N].lost_points_detail_list.[N].deducted_condition
    string    扣分条件
  batch_inspection_report_list.[N].lost_points_detail_list.[N].deducted_formula
    string    扣分规则
  batch_inspection_report_list.[N].lost_points_detail_list.[N].suggestions
    string    优化建议
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "batch_inspection_report_list": [
    {
      "cpu": 0,
      "create_at": 0,
      "disk_size": 0,
      "end_at": 0,
      "health_rank": "string",
      "instance_id": "string",
      "instance_name": "string",
      "lost_points_detail_list": [
        {
          "deducted_condition": "string",
          "deducted_formula": "string",
          "deducted_points": 0,
          "metric": "string",
          "metric_value": 0,
          "risk_level": "string",
          "suggestions": "string"
        }
      ],
      "mem": 0,
      "score": 0,
      "start_at": 0,
      "task_id": "string"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
