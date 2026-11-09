# ShowLogBackup

该接口用于查询日志信息。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/logs/search`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud CSS ShowLogBackup/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSS ShowLogBackup/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "instance_name": "css-4312-ess-esn-1-1",
    "keyword": "string",
    "level": "INFO",
    "limit": 0,
    "log_type": "instance",
    "time_index": "string"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CSS ShowLogBackup/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
