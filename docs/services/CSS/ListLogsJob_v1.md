# ListLogsJob

该接口用于查询具体某个集群的日志任务记录列表。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/clusters/{{cluster_id}}/logs/records`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    指定查询集群ID。
  --limit
    optional    integer    query    指定查询个数，默认值为10，即一次查询10个任务信息。
  --offset
    optional    integer    query    指定查询起始值，默认值为1，即从第1个任务开始查询。
```

## 请求示例

```bash
hcloud CSS ListLogsJob/v1 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  clusterLogRecord.[N].id
    string    日志任务ID，通过系统UUID生成。
  clusterLogRecord.[N].clusterId
    string    集群ID。
  clusterLogRecord.[N].createAt
    string    创建时间。格式：Unix时间戳格式。
  clusterLogRecord.[N].logPath
    string    日志在OBS桶中的备份路径。
  clusterLogRecord.[N].status
    string    任务状态。
    - RUNNING: 备份行中。
    - SUCCESS: 备份成功。
    - FAIL: 备份失败。
  clusterLogRecord.[N].finishedAt
    integer    结束时间，当创建未结束时结束时间为null。格式：Unix时间戳格式。
  clusterLogRecord.[N].jobTypes
    string    任务类型。
    - Manual: 手动备份。
    - Auto： 自动备份。
  clusterLogRecord.[N].failedMsg
    string    错误信息。当任务状态没有处于失败状态时该字段为null。
  clusterLogRecord.[N].jobId
    string    任务ID。
  totalSize
    integer    **参数解释**：
    日志记录总条数。
    **取值范围**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "clusterLogRecord": [
    {
      "clusterId": "4213d908-f5dc-4633-8401-cfd7175fca0c",
      "createAt": 1656042837000,
      "failedMsg": null,
      "finishedAt": null,
      "id": "d455a541-597e-4846-a6be-baad0ea361b1",
      "jobId": "2c9080df7c171342017c5e0884f8011c",
      "jobTypes": "Manual",
      "logPath": "css-backup-1610678043608/css/log",
      "status": "RUNNING"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
