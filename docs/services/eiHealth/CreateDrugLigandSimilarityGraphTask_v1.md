# CreateDrugLigandSimilarityGraphTask

创建配体相似性图计算任务

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/eihealth-projects/{{eihealth_project_id}}/drug-common/ligand/similarity-graph`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --eihealth_project_id
    required    string    path    平台项目ID，您可以在平台单击所需的项目名称，进入项目设置页面查看。
  --ligands.[N].name
    required    string    body    配体分子唯一名字，受体中的建议使用"{氨基酸}:{链}:{编号}"
  --ligands.[N].smiles
    required    string    body    分子SMILES表达式
  --mode
    required    string    body    创建配体相似度图的模式：中心模式、自由模式
  --ligands.[N].main
    optional    boolean    body    配体是否为主要配体，在中心模式下，必须指定1个主要配体
```

## 请求示例

1. 执行 `hcloud eiHealth CreateDrugLigandSimilarityGraphTask/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth CreateDrugLigandSimilarityGraphTask/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "ligands": [
      {
        "main": true,
        "name": "value",
        "smiles": "value"
      }
    ],
    "mode": "value"
  },
  "path": {
    "eihealth_project_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud eiHealth CreateDrugLigandSimilarityGraphTask/v1 --cli-profile=profileName --cli-jsonInput=request.json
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
  "id": "c05ebc2029c24699af2354f67391604c"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
