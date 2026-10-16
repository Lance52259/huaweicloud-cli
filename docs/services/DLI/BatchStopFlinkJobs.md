# BatchStopFlinkJobs

批量停止正在运行的Flink作业。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/streaming/jobs/stop`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --job_ids.[N]
    required    array<integer>    body    -
  --trigger_savepoint
    optional    boolean    body    在停止作业之前，用户可以选择是否对作业创建保存点，保存作业的状态信息。类型为boolean。
    
    当triggerSavePoint为true时，表示创建保存点。
    当triggerSavePoint为false时，表示不创建保存点。默认为false。
```

## 请求示例

1. 执行 `hcloud DLI BatchStopFlinkJobs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI BatchStopFlinkJobs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "job_ids": [
      {}
    ],
    "trigger_savepoint": true
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DLI BatchStopFlinkJobs --cli-profile=profileName --cli-jsonInput=request.json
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
    "message": "作业停止请求下发成功"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
