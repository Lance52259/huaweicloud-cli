# ListSlowlogStatistics

获取慢日志统计信息

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/slowlog/statistics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --instance_id
    required    string    path    实例ID。
  --cur_page
    required    integer    query    当前页号
  --end_date
    required    string    query    结束时间，格式为“yyyy-mm-ddThh:mm:ssZ”。其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
  --per_page
    required    integer    query    每页多少条记录，取值范围0~100
  --start_date
    required    string    query    开始时间，格式为“yyyy-mm-ddThh:mm:ssZ”。其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
  --type
    required    string    query    语句类型，ALL表示查询所有语句类型，也可指定日志类型
    - INSERT
    - UPDATE
    - SELECT
    - DELETE
    - CREATE
    - ALL
  --sort
    optional    string    query    取值范围："executeTime",表示按执行时间降序排序，不传或者传其他表示按执行次数降序排序
```

## 请求示例

1. 执行 `hcloud RDS ListSlowlogStatistics --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS ListSlowlogStatistics --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "cur_page": 1,
    "end_date": "value",
    "per_page": 1,
    "sort": "value",
    "start_date": "value",
    "type": "value"
  }
}
```

```bash
hcloud RDS ListSlowlogStatistics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "pageNumber": 1,
  "pageRecord": 100,
  "slowLogList": [],
  "totalRecord": 0
}
```
### 错误响应示例（HTTP default）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例名称已存在。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
