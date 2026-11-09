# CreateMolBatchDownloadTask

创建分子或分子复合物批量下载任务

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/eihealth-projects/{{eihealth_project_id}}/drug-common/toolkit/batch-download`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud eiHealth CreateMolBatchDownloadTask/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth CreateMolBatchDownloadTask/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "format": "pdb",
    "job_id": "1296790078dbc",
    "job_result_url": "ch-test:/job-results/docking/Molecule Docking-20230825-conformation-test-8f8a/result.json",
    "mode": "MOL",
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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud eiHealth CreateMolBatchDownloadTask/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
