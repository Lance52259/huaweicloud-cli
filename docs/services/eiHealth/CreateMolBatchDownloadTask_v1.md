# CreateMolBatchDownloadTask

创建分子或分子复合物批量下载任务

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/eihealth-projects/{{eihealth_project_id}}/drug-common/toolkit/batch-download`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --eihealth_project_id
    required    string    path    平台项目ID。
  --job_id
    required    string    body    作业ID
  --job_result_url
    required    string    body    作业结果文件url
  --mode
    required    string    body    下载类型：MOL（小分子）、COMPLEX（复合物）
  --selected.[N]
    required    array<integer>    body    选中下载的分子下标
  --format
    optional    string    body    **参数解释**：
    文件格式：pdb、sdf（仅下载小分子时支持此格式）。
    **约束限制**：
    不涉及
    **取值范围**：
    - pdb：pdb文件格式。
    - sdf：sdf文件格式，仅下载小分子时支持此格式。
    **默认取值**：
    pdb
```

## 请求示例

1. 执行 `hcloud eiHealth CreateMolBatchDownloadTask/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth CreateMolBatchDownloadTask/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "format": "value",
    "job_id": "value",
    "job_result_url": "value",
    "mode": "value",
    "selected": [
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
hcloud eiHealth CreateMolBatchDownloadTask/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  id
    string    任务ID
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "id": "201213668789088"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
