# CreateDrugLigandSimilarityGraphTask

创建配体相似性图计算任务

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/eihealth-projects/{{eihealth_project_id}}/drug-common/ligand/similarity-graph`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud eiHealth CreateDrugLigandSimilarityGraphTask/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth CreateDrugLigandSimilarityGraphTask/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud eiHealth CreateDrugLigandSimilarityGraphTask/v1 --cli-profile=profileName --cli-jsonInput=request.json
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
  "id": "c05ebc2029c24699af2354f67391604c"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
