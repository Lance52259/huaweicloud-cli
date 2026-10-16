# ListAutoIncrementUsage

查询自增配额

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/list-auto-increment-usage`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    使用语言
  --instance_id
    required    string    path    实例id
  --ratio
    required    string    body    自增 ID 使用比例过滤值，只返回超过该比例的自增 ID 使用数据。取值为 0~1 的小数，默认为0
  --real_time
    required    boolean    body    是否获取实时数据：
    true：实时查询实例上数据并计算。最小查询时间粒度为 10 分钟，即有 10 分钟内的数据时，即使传递 true 也不进行实时查询。
    false：当有近两小时的数据时，返回该数据，否则查询实例上最新数据。
  --database.[N]
    optional    array<string>    body    数据库名。传入此参数时，查询指定数据库中表自增 ID 使用情况，不传入时查询实例上所有数据库的表自增 ID 使用情况。
  --limit
    optional    string    body    每次获取的数量
  --offsite
    optional    string    body    偏移值
```

## 请求示例

1. 执行 `hcloud DAS ListAutoIncrementUsage --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ListAutoIncrementUsage --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "database": [
      {}
    ],
    "limit": "value",
    "offsite": "value",
    "ratio": "value",
    "real_time": true
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DAS ListAutoIncrementUsage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    任务执行状态。
    取值：
    	值为“Running”，表示任务正在执行。
    	值为“Completed”，表示任务执行成功。
    	值为“Failed”，表示任务执行失败。
  total
    integer    数量
  auto_increment_usage_list.[N].database
    string    数据库名
  auto_increment_usage_list.[N].table
    string    表名
  auto_increment_usage_list.[N].column
    string    列名
  auto_increment_usage_list.[N].current_value
    string    自增ID当前值
  auto_increment_usage_list.[N].max_value
    string    该数据类型的自增 ID 支持的最大值。
  auto_increment_usage_list.[N].ratio
    string    自增ID使用比例
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "auto_increment_usage_list": [
    "string"
  ],
  "status": "Completed",
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
