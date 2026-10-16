# ListFlinkJobs

查询当前用户的作业列表，可以根据作业ID作为ID，查询大于ID或小于ID的限定条数的作业，默认查询全部状态的作业，也可以设定运行中或其他状态条件。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/streaming/jobs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --job_type
    optional    string    query    参数解释:  作业类型 示例: flink_jar_job
    约束限制:  无
    取值范围: flink_sql_job（flink sql作业） flink_opensource_sql_job（flink opensource sql作业） flink_sql_edge_job（flink sql边缘作业） flink_jar_job（flink自定义作业）
    默认取值: 无
  --limit
    optional    integer    query    参数解释:  返回的数据条数。默认为10 示例: 100
    约束限制:  无
    取值范围: 大于等于0的整数
    默认取值: 10
  --name
    optional    string    query    参数解释:  作业名称 示例: myjob
    约束限制:  长度在[0,57]的字符串
    取值范围: 无
    默认取值: 无
  --offset
    optional    integer    query    参数解释:  作业偏移量 示例: 10000
    约束限制:  无
    取值范围: 大于等于0的整数
    默认取值: 0
  --order
    optional    string    query    参数解释:  查询结果排序 示例: asc
    约束限制:  无
    取值范围: asc desc
    默认取值: desc
  --queue_name
    optional    string    query    参数解释:  队列名称 示例: queue1
    约束限制:  无
    取值范围: 无
    默认取值: 无
  --root_job_id
    optional    integer    query    参数解释:  边缘父作业ID, 用于查询指定边缘作业的子作业。不带该参数时, 查询所有非边缘作业和边缘父作业, 不包括边缘子作业 示例: 548483
    约束限制:  无
    取值范围: 无
    默认取值: 无
  --show_detail
    optional    boolean    query    参数解释:  是否返回作业详情信息 示例: false
    约束限制:  无
    取值范围: true,false
    默认取值: false
  --status
    optional    string    query    参数解释:  作业状态 示例: job_submitting
    约束限制:  无
    取值范围: job_init（草稿） job_submitting（提交中） job_submit_fail（提交失败） job_running（运行中） job_running_exception（运行异常） job_downloading（下载中） job_idle（空闲） job_canceling（停止中） job_cancel_success（已停止） job_cancel_fail（停止失败） job_savepointing（保存点创建中） job_arrearage_stopped（因欠费被停止） job_arrearage_recovering（欠费作业恢复中） job_finish（已完成）
    默认取值: 无
  --sys_enterprise_project_name
    optional    string    query    参数解释:  企业项目名称 示例: DLI
    约束限制:  无
    取值范围: 无
    默认取值: 无
  --tags
    optional    string    query    参数解释:  标签列表 示例: key_zy1=zy01,AA=aa
    约束限制:  符合键值对格式(如“key=value”)的字符串
    取值范围: 无
    默认取值: 无
  --user_name
    optional    string    query    参数解释:  用户名，可作为筛选条件 示例: ei_dlics_d00352431
    约束限制:  无
    取值范围: 无
    默认取值: 无
```

## 请求示例

1. 执行 `hcloud DLI ListFlinkJobs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI ListFlinkJobs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "job_type": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "order": "value",
    "queue_name": "value",
    "root_job_id": 1,
    "show_detail": true,
    "status": "value",
    "sys_enterprise_project_name": "value",
    "tags": "value",
    "user_name": "value"
  }
}
```

```bash
hcloud DLI ListFlinkJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_success": "true",
  "job_list": {
    "jobs": [
      {
        "create_time": 1578892414688,
        "desc": "",
        "duration": 0,
        "graph_editor_enabled": false,
        "has_savepoint": false,
        "job_id": 146,
        "job_type": "flink_sql_job",
        "name": "aaaaa",
        "root_id": -1,
        "status": "job_init",
        "status_desc": "",
        "user_name": ""
      }
    ],
    "total_count": 26
  },
  "message": "作业列表查询成功"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLI.23001",
  "error_msg": "查询作业列表失败，使用了错误的offset参数请设置不小于0的offset参数获取作业列表"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
