# ListErrorLogsNew

查询数据库错误日志。(与原v3接口相比修改offset,符合华为云服务开放 API遵从性规范3.0)

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3.1/{{project_id}}/instances/{{instance_id}}/errorlog`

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
  --end_date
    required    string    query    结束时间，格式为“yyyy-mm-ddThh:mm:ssZ”。
    其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
    只能查询当前时间前一个月内的错误日志。
  --start_date
    required    string    query    开始时间，格式为“yyyy-mm-ddThh:mm:ssZ”。
    其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
  --level
    optional    string    query    日志级别，默认为ALL。
  --limit
    optional    integer    query    每页多少条记录，取值范围是1~100，不填时默认为10。
  --offset
    optional    integer    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
```

## 请求示例

1. 执行 `hcloud RDS ListErrorLogsNew --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS ListErrorLogsNew --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "end_date": "value",
    "level": "value",
    "limit": 1,
    "offset": 1,
    "start_date": "value"
  }
}
```

```bash
hcloud RDS ListErrorLogsNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error_log_list": [
    {
      "content": "Slave I/O for channel '': error connecting to master 'rdsRepl@172.16.30.111:3306' - retry-time: 60  retries: 1, Error_code: 203",
      "level": "ERROR",
      "time": "2018-12-04T14:24:42"
    },
    {
      "content": "Slave I/O for channel '': error connecting to master 'rdsRepl@172.11.11.111:8081' - retry-time: 60  retries: 1, Error_code: 203",
      "level": "ERROR",
      "time": "2018-12-04T14:24:42"
    }
  ],
  "total_record": 2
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
