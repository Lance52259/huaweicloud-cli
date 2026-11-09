# CreateFepJob

创建自由能微扰作业

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/eihealth-projects/{{eihealth_project_id}}/drug-jobs/fep`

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
  --graph.center_id
    required    string    body    中心配体名称
  --graph.pairs.[N].ligand_ids.[N]
    required    array<string>    body    配体对
  --ligands.[N].file.source
    required    string    body    受体的数据源：外部网络数据（如RCSB在线数据库）、用户私有数据中心、承载租户公共数据（含样例/公共库）
  --ligands.[N].index
    required    integer    body    配体索引（从0起编号）
  --ligands.[N].name
    required    string    body    配体名称，若无名称则自动命名，格式为UNK+索引（从1起编号）
  --ligands.[N].smiles
    required    string    body    分子SMILES表达式
  --receptor.source
    required    string    body    受体的数据源：外部网络数据（如RCSB在线数据库）、用户私有数据中心、承载租户公共数据（含样例/公共库）
  --add_membrane
    optional    boolean    body    是否加膜处理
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
  --ligands.[N].file.data
    optional    string    body    文件原始数据，仅数据源为RAW时提供
  --ligands.[N].file.format
    optional    string    body    文件格式，支持PDB、SDF、MOL2、SMI，仅数据源为RAW时提供
  --ligands.[N].file.url
    optional    string    body    文件URL，当数据源为外部网络数据时为https地址；用户私有数据中心为项目路径、公共数据场景为obs地址
  --params.equilibrium_time
    optional    number    body    平衡时长，单位ns，范围为0-10，不包含0，默认为1ns
  --params.num_equilibrium_steps
    optional    integer    body    平衡步数，默认为500000
  --params.num_lambda
    optional    integer    body    lambda个数
  --params.num_pre_equilibrium_steps
    optional    integer    body    预平衡步数，默认为50000
  --params.pre_equilibrium_time
    optional    number    body    预平衡时长，单位ps，范围为0-200，不包含0，默认为100ps
  --params.timestep_size
    optional    number    body    时间步长，单位ps，取值范围：大于0，小于等于0.005
  --receptor.data
    optional    string    body    文件原始数据，仅数据源为RAW时提供
  --receptor.format
    optional    string    body    文件格式，仅支持PDB，仅数据源为RAW时提供
  --receptor.url
    optional    string    body    文件URL，当数据源为外部网络数据时为https地址；用户私有数据中心为项目路径、公共数据场景为obs地址
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud eiHealth CreateFepJob/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth CreateFepJob/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "add_membrane": true,
    "basic_info": {
      "labels": [
        {}
      ],
      "name": "demo-job",
      "upstream_job_info": "{\"job_id\":\"demo-job-id\",\"job_name\":\"demo-job-name\"}"
    },
    "graph": {
      "center_id": "GLY:A:514",
      "pairs": [
        {
          "ligand_ids": [
            {}
          ]
        }
      ]
    },
    "ligands": [
      {
        "file": {
          "data": "raw_data",
          "format": "PDB",
          "source": "EXTRANET",
          "url": "https://files.rcsb.org/download/1TQN.pdb"
        },
        "index": 0,
        "name": "UNK1",
        "smiles": "CC"
      }
    ],
    "params": {
      "equilibrium_time": 0,
      "num_equilibrium_steps": 50000,
      "num_lambda": 20,
      "num_pre_equilibrium_steps": 50000,
      "pre_equilibrium_time": 0,
      "timestep_size": 0.002
    },
    "receptor": {
      "data": "raw_data",
      "format": "PDB",
      "source": "EXTRANET",
      "url": "https://files.rcsb.org/download/1TQN.pdb"
    }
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
hcloud eiHealth CreateFepJob/v1 --cli-profile=profileName --cli-jsonInput=request.json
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
