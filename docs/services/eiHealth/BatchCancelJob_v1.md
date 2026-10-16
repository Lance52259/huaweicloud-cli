# BatchCancelJob

批量取消作业

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/eihealth-projects/{{eihealth_project_id}}/jobs/batch-terminate`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Force
    optional    boolean    header    是否强制停止作业
  --eihealth_project_id
    required    string    path    平台项目ID，您可以在平台单击所需的项目名称，进入项目设置页面查看。
  --ids.[N]
    required    array<string>    body    批量操作作业id列表
```

## 请求示例

1. 执行 `hcloud eiHealth BatchCancelJob/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth BatchCancelJob/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "ids": [
      {}
    ]
  },
  "path": {
    "eihealth_project_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud eiHealth BatchCancelJob/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].id
    string    作业id
  [N].status
    string    批量操作作业的结果
  [N].message
    string    操作结果失败信息，仅在操作失败时会返回
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "id": "baabcb56-5bb6-11eb-8a0d-fa163e3ddba1",
    "message": "string",
    "status": "SUCCEEDED"
  }
]
```
### 成功响应示例（HTTP 207）

```json
[
  {
    "id": "baabcb56-5bb6-11eb-8a0d-fa163e3ddba1",
    "message": "string",
    "status": "SUCCEEDED"
  },
  {
    "id": "baabcb56-5bb6-11eb-8a0d-fa163e3ddba2",
    "message": "string",
    "status": "FAILED"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
