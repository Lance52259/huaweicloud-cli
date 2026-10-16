# ExportJobList

批量导出作业

- 云服务：DGC（DGC）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/jobs/batch-export`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    optional    string    header    工作空间id
  --exportDepend
    optional    boolean    body    是否导出作业依赖的脚本和资源，取值为true或者false，不传该值时，默认为true。
  --exportStatus
    optional    string    body    导出作业的状态，取值如下：
    - DEVELOP: 开发态，默认是开发态
    - SUBMIT: 提交态
  --jobList.[N]
    optional    array<string>    body    -
  --obsPath
    optional    string    body    当导出到obs时，需要指定obs路径，样例：obs://test_bucket/job_nodes/
```

## 请求示例

1. 执行 `hcloud DGC ExportJobList --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DGC ExportJobList --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "exportDepend": true,
    "exportStatus": "value",
    "jobList": [
      {}
    ],
    "obsPath": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DGC ExportJobList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
