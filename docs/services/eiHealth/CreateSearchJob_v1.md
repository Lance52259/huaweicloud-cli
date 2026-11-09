# CreateSearchJob

创建分子搜索作业

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/eihealth-projects/{{eihealth_project_id}}/drug-jobs/search`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --eihealth_project_id
    required    string    path    平台项目ID。
  --basic_info.name
    required    string    body    作业的名称，取值范围：[5,64]，允许大小写字母、数字、空格、下划线(_)和中划线(-),只能以数字或字母开头
  --smiles
    required    string    body    分子SMILES表达式
  --basic_info.labels.[N]
    optional    array<string>    body    标签，取值范围[0,5]，单个标签最大长度32字符，支持中文、字母、数字、空格、下划线和中划线，且不能以空格开头或者结尾。
  --basic_info.upstream_job_info
    optional    string    body    **参数解释**：
    上游作业信息。
    **约束限制**：
    不涉及
    **取值范围**：
    长度为[1-10240]个字符。
    **默认取值**：
    不涉及
  --custom_databases.[N]
    optional    array<string>    body    可供搜索分子的自定义数据库id列表
  --databases.[N]
    optional    array<string>    body    可供搜索分子的公共数据库名称列表
  --model_ids.[N]
    optional    array<string>    body    模型id列表
  --scaffold
    optional    string    body    分子骨架表达式
  --search_method
    optional    string    body    -
  --top_n
    optional    integer    body    最相似的top_n个
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud eiHealth CreateSearchJob/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth CreateSearchJob/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "basic_info": {
      "labels": [
        {}
      ],
      "name": "demo-job",
      "upstream_job_info": "{\"job_id\":\"demo-job-id\",\"job_name\":\"demo-job-name\"}"
    },
    "custom_databases": [
      {}
    ],
    "databases": [
      {}
    ],
    "model_ids": [
      {}
    ],
    "scaffold": "CN(C)CCN(C)C1",
    "search_method": "ECFP_4",
    "smiles": "CN(C)CCN(C)C1=NC(OCC(F)(F)F)=C(NC2=NC=CC(=N2)C2=CN(C)C3=C2C=CC=C3)C=C1NC(=O)C=C",
    "top_n": 0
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
hcloud eiHealth CreateSearchJob/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  id
    string    作业id
  limit_concurrency
    integer    限制的并发量
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "id": "baabcb56-5bb6-11eb-8a0d-fa163e3ddba1",
  "limit_concurrency": 50
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
