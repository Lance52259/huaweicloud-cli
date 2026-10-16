# ListLtsErrorLogDetails

获取指定实例的错误日志详情列表。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`POST /v3.1/{{project_id}}/instances/{{instance_id}}/error-logs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --instance_id
    required    string    path    实例ID。
  --end_time
    required    string    body    结束时间，格式为“yyyy-mm-ddThh:mm:ssZ”。
    
    其中，T指某个时间的开始；Z指时区偏移量，例如偏移1个小时显示为+0100。
  --limit
    required    integer    body    查询记录数。
  --node_id
    required    string    body    节点ID。
  --start_time
    required    string    body    开始时间，格式为“yyyy-mm-ddThh:mm:ssZ”。
    
    其中，T指某个时间的开始；Z指时区偏移量，例如偏移1个小时显示为+0100。
  --level
    optional    string    body    日志级别，默认为ALL。
    
    取值范围：
    - ALL
    - INFO
    - LOG
    - WARNING
    - ERROR
    - FATAL
    - PANIC
    - NOTE
  --line_num
    optional    string    body    日志单行序列号，第一次查询时不需要此参数,后续分页查询时需要使用,可从上次查询的返回信息中获取。
```

## 请求示例

1. 执行 `hcloud GaussDB ListLtsErrorLogDetails --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ListLtsErrorLogDetails --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "end_time": "value",
    "level": "value",
    "limit": 1,
    "line_num": "value",
    "node_id": "value",
    "start_time": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB ListLtsErrorLogDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_log_list.[N].node_id
    string    节点ID。
  error_log_list.[N].time
    string    执行时间。
  error_log_list.[N].level
    string    日志级别。
  error_log_list.[N].content
    string    错误日志内容。
  error_log_list.[N].line_num
    string    日志单行序列号。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error_log_list": [
    {
      "content": "[MY013508] [Repl] do failed: 1",
      "level": "ERROR",
      "line_num": 1669344916000,
      "node_id": "cc07c60e94ec4575989840e648fb4f66no07",
      "time": "2022-11-25T10:55:16.000"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
