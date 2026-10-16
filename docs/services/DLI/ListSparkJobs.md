# ListSparkJobs

该API用于查询Project下某队列批处理作业的列表。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`GET /v2.0/{{project_id}}/batches`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_name
    optional    string    query    参数解释:   DLI队列名称，不填写则获取当前Project下所有批处理作业(不推荐使用) 示例: cluster1
    约束限制:  匹配正则表达式'^(?!_)(?![0-9]+$)[A-Za-z0-9_]*$'的字符串
    取值范围: 无
    默认取值: 无
  --end
    optional    integer    query    参数解释:   用于查询开始时间在该时间点之前的作业。时间格式为unix时间戳，单位：毫秒 示例: 156789546456
    约束限制:  无
    取值范围: 大于等于0的整数
    默认取值: 无
  --from
    optional    integer    query    参数解释:   起始批处理作业的索引号，默认从0开始 示例: 0
    约束限制:  无
    取值范围: 大于等于0的整数
    默认取值: 无
  --job-id
    optional    string    query    参数解释:   批处理作业的ID 示例: 03923a72-5ace-466a-a573-e8c7b08b8cf3
    约束限制:  匹配正则表达式'^[A-Fa-f0-9_-]*$'的字符串
    取值范围: 无
    默认取值: 无
  --job_name
    optional    string    query    参数解释:   批处理作业的名称 示例: dli_test
    约束限制:  无
    取值范围: 无
    默认取值: 无
  --order
    optional    string    query    参数解释:   指定作业排序方式 示例: DURATION_DESC
    约束限制:  无
    取值范围: DURATION_DESC（作业运行时长降序） DURATION_ASC（作业运行时长升序） CREATE_TIME_DESC（作业提交时间降序） CREATE_TIME_ASC（作业提交时间升序）
    默认取值: 无
  --queue_name
    optional    string    query    参数解释:   队列名称 示例: 03923a72-5ace-466a-a573-e8c7b08b8cf3
    约束限制:  匹配正则表达式'^[A-Fa-f0-9_-]*$'的字符串
    取值范围: 无
    默认取值: 无
  --size
    optional    integer    query    参数解释:   查询批处理作业的数量 示例: 1
    约束限制:  无
    取值范围: 无
    默认取值: 100
  --start
    optional    integer    query    参数解释:   用于查询开始时间在该时间点之后的作业。时间格式为unix时间戳，单位：毫秒 示例: 156456784655
    约束限制:  无
    取值范围: 大于等于0的整数
    默认取值: 无
  --state
    optional    string    query    参数解释:   批处理作业的状态 示例: success
    约束限制:  无
    取值范围: starting（批处理作业正在启动） running（批处理作业正在执行任务） dead（批处理作业已退出） success（批处理作业执行成功） recovering（批处理作业正在恢复）
    默认取值: 无
```

## 请求示例

1. 执行 `hcloud DLI ListSparkJobs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI ListSparkJobs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cluster_name": "value",
    "end": 1,
    "from": 1,
    "job-id": "value",
    "job_name": "value",
    "order": "value",
    "queue_name": "value",
    "size": 1,
    "start": 1,
    "state": "value"
  }
}
```

```bash
hcloud DLI ListSparkJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "from": 0,
  "sessions": [
    {
      "appId": "XX",
      "cluster_name": "XX",
      "create_time": 1572260764758,
      "duration": 1185498,
      "id": "XX",
      "kind": "XX",
      "log": [],
      "name": "test",
      "owner": "XX",
      "proxyUser": "XX",
      "queue": "XX",
      "sc_type": "CUSTOMIZED",
      "state": "dead",
      "update_time": 1572261950256
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
