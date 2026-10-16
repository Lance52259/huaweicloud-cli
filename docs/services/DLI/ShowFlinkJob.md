# ShowFlinkJob

查看一个Flink作业的详情信息。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/streaming/jobs/{{job_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --job_id
    required    integer    path    作业ID。
```

## 请求示例

```bash
hcloud DLI ShowFlinkJob --cli-profile=profileName --project_id=value --job_id=1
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
  "job_detail": {
    "create_time": 1578466221525,
    "desc": "",
    "entrypoint_args": null,
    "execution_graph": null,
    "job_config": {
      "checkpoint_enabled": false,
      "checkpoint_interval": 10,
      "checkpoint_mode": "exactly_once",
      "config_url": null,
      "cu_number": 2,
      "dependency_files": [
        "FemaleInfoCollection.jar",
        "ReadFromResource"
      ],
      "dependency_jars": [
        "FemaleInfoCollection.jar",
        "S3aBatchTest.jar"
      ],
      "dirty_data_strategy": null,
      "edge_group_ids": null,
      "entrypoint": "FemaleInfoCollection.jar",
      "executor_cu_number": null,
      "executor_number": null,
      "graph_editor_data": "",
      "graph_editor_enabled": false,
      "idle_state_retention": 3600,
      "log_enabled": false,
      "manager_cu_number": 1,
      "obs_bucket": null,
      "parallel_number": 1,
      "resource_config": {
        "jobmanager_resource_spec": {
          "cpu": 1,
          "memory": "4G"
        },
        "max_slot": 1,
        "parallel_number": 1,
        "taskmanager_resource_spec": {
          "cpu": 1,
          "memory": "4G"
        }
      },
      "resource_config_version": "v1",
      "restart_when_exception": false,
      "root_id": -1,
      "smn_topic": null,
      "udf_jar_url": null
    },
    "job_id": 104,
    "job_type": "flink_jar_job",
    "main_class": null,
    "name": "jptest",
    "project_id": "330e068af1334c9782f4226acc00a2e2",
    "queue_name": "flinktest",
    "run_mode": "exclusive_cluster",
    "savepoint_path": null,
    "sql_body": "",
    "start_time": null,
    "status": "job_init",
    "status_desc": "",
    "update_time": 1578467395713,
    "user_id": "011c99a26ae84a1bb963a75e7637d3fd"
  },
  "message": "作业详情查询成功"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLI.16001",
  "error_msg": "作业id不存在请提供一个可用的jobId, jobId可以从数据湖探索服务的作业列表页获取"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
