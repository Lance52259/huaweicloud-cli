# BatchRunFlinkJobs

触发批量运行Flink作业。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/streaming/jobs/run`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --job_ids.[N]
    required    array<integer>    body    -
  --resume_savepoint
    optional    boolean    body    是否将作业从最近创建的保存点恢复。类型为boolean。
    
    当resume_savepoint为true时，表示作业从最近创建的保存点恢复。
    当resume_savepoint为false时，表示不恢复正常启动。默认为false。
```

## 请求示例

1. 执行 `hcloud DLI BatchRunFlinkJobs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI BatchRunFlinkJobs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "job_ids": [
      {}
    ],
    "resume_savepoint": true
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DLI BatchRunFlinkJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "is_success": "true",
    "message": "作业提交请求下发成功"
  },
  {
    "is_success": "true",
    "message": "作业提交请求下发成功"
  },
  {
    "is_success": "true",
    "message": "作业提交请求下发成功"
  },
  {
    "is_success": "true",
    "message": "作业提交请求下发成功"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
