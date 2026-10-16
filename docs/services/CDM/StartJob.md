# StartJob

启动作业接口。

- 云服务：CDM（CDM）
- 接口版本：v1
- 请求方式：`PUT /v1.1/{{project_id}}/clusters/{{cluster_id}}/cdm/job/{{job_name}}/start`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID
  --job_name
    required    string    path    作业名称
  --variables
    optional    object    body    启动作业，配置变量参数，作业配置无变量时，为空对象
```

## 请求示例

1. 执行 `hcloud CDM StartJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDM StartJob --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "variables": "value"
  },
  "path": {
    "cluster_id": "value",
    "job_name": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CDM StartJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  submissions.[N].isIncrementing
    boolean    作业是否为增量迁移
  submissions.[N].delete_rows
    integer    删除数据行数
  submissions.[N].update_rows
    integer    更新数据行数
  submissions.[N].write_rows
    integer    写入数据行数
  submissions.[N].submission-id
    integer    作业提交id
  submissions.[N].job-name
    string    作业名称
  submissions.[N].creation-user
    string    创建用户
  submissions.[N].creation-date
    integer    创建时间，单位：毫秒。
  submissions.[N].execute-date
    integer    执行时间
  submissions.[N].progress
    number    作业进度，失败时为“-1”，其它情况为0～100
  submissions.[N].status
    string    作业状态：
    - BOOTING：启动中。
    - FAILURE_ON_SUBMIT：提交失败。
    - RUNNING：运行中。
    - SUCCEEDED：成功。
    - FAILED：失败。
    - UNKNOWN：未知。
    - NEVER_EXECUTED：未被执行
  submissions.[N].isStopingIncrement
    string    是否停止增量迁移
  submissions.[N].is-execute-auto
    boolean    是否定时执行作业
  submissions.[N].last-update-date
    integer    作业最后更新时间
  submissions.[N].last-update-user
    string    最后更新作业状态的用户
  submissions.[N].isDeleteJob
    boolean    作业执行完成后是否删除
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "submissions": [
    {
      "creation-date": 1536905778725,
      "creation-user": "cdm",
      "job-name": "jdbc2hive",
      "progress": 1,
      "status": "BOOTING"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
