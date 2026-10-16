# ListRiskTrend

查询资源风险实例风险趋势

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/risk-trend`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --datastore_type
    required    string    query    数据库类型
  --end_at
    required    integer    query    结束时间
  --metric_code
    required    string    query    指标码
  --start_at
    required    integer    query    开始时间
```

## 请求示例

1. 执行 `hcloud DAS ListRiskTrend --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ListRiskTrend --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "datastore_type": "value",
    "end_at": 1,
    "metric_code": "value",
    "start_at": 1
  }
}
```

```bash
hcloud DAS ListRiskTrend --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  metric_code
    string    指标码
  metric.series.[N]
    array<number>    数值
  metric.timestamps.[N]
    array<integer>    时间戳
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "metric": {
    "series": [
      1,
      1,
      1,
      1,
      1,
      1,
      1,
      1,
      1,
      1,
      1,
      1,
      1,
      1,
      1,
      1,
      1,
      1,
      1,
      1,
      1,
      1,
      1,
      1,
      1,
      1,
      1,
      1
    ],
    "timestamps": [
      1736402220,
      1736402280,
      1736402340,
      1736402400,
      1736402460,
      1736402520,
      1736402580,
      1736402640,
      1736402700,
      1736402760,
      1736402820,
      1736402880,
      1736402940,
      1736403000,
      1736403060,
      1736403120,
      1736403180,
      1736403240,
      1736403300,
      1736403360,
      1736403420,
      1736403480,
      1736403540,
      1736403600,
      1736403660,
      1736403720,
      1736403780,
      1736403840
    ]
  },
  "metric_code": "sys001_cpu_usage"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
