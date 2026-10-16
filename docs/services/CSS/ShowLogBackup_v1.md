# ShowLogBackup

该接口用于查询日志信息。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/logs/search`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    指定查询集群ID。
  --instance_name
    required    string    body    节点名称。通过[查询集群详情](ShowClusterDetail.xml)获取instances中的name属性。
  --log_type
    required    string    body    日志类型。可查询的日志类型为：deprecation，indexingSlow，searchSlow， instance。
  --keyword
    optional    string    body    基于日志内容字段值需要过滤的关键字，注意搜索到的日志包含关键字。
  --level
    optional    string    body    日志级别。可查询的日志级别为：INFO，ERROR，DEBUG，WARN。
  --limit
    optional    integer    body    指定返回日志的条数，默认返回100条，最大返回10000条日志，且日志大小不超过1MB。
  --time_index
    optional    string    body    返回指定时间之前的日志。
```

## 请求示例

1. 执行 `hcloud CSS ShowLogBackup/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSS ShowLogBackup/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "instance_name": "value",
    "keyword": "value",
    "level": "value",
    "limit": 1,
    "log_type": "value",
    "time_index": "value"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CSS ShowLogBackup/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  logList.[N].content
    string    日志内容。
  logList.[N].date
    string    日期。
  logList.[N].level
    string    日志级别。
  type
    string    查询日志的类型。
  completed
    boolean    **参数解释**：
    日志文件是否已经查询完。
    **取值范围**：
    - true： 日志文件已经查询完，没有更多结果了。
    - false：日志文件未查询完，因日志条数已达到请求条数或者日志大小达到1MB，查询提前返回结果。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "logList": [
    {
      "content": "xxxxxx",
      "date": "2021-10-08T03:55:54,718",
      "level": "INFO"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
