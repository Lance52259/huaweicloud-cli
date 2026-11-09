# CreateDockingJob

创建分子对接作业

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/eihealth-projects/{{eihealth_project_id}}/drug-jobs/docking`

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
  --ligands.[N].count
    required    integer    body    计算个数
  --ligands.[N].ligand.source
    required    string    body    受体的数据源：外部网络数据（如RCSB在线数据库）、用户私有数据中心、承载租户公共数据（含样例/公共库）
  --receptors.[N].bounding_box.center.[N]
    required    array<number>    body    口袋中心坐标； x, y, z轴的坐标
  --receptors.[N].bounding_box.size.[N]
    required    array<number>    body    口袋尺寸大小；  x, y, z轴的大小
  --receptors.[N].receptor.source
    required    string    body    受体的数据源：外部网络数据（如RCSB在线数据库）、用户私有数据中心、承载租户公共数据（含样例/公共库）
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
  --engine
    optional    string    body    引擎，默认为AUTODOCK_VINA
  --ligands.[N].ligand.data
    optional    string    body    文件原始数据，仅数据源为RAW时提供
  --ligands.[N].ligand.format
    optional    string    body    文件格式，支持PDB、SDF、MOL2、SMI，仅数据源为RAW时提供
  --ligands.[N].ligand.url
    optional    string    body    文件URL，当数据源为外部网络数据时为https地址；用户私有数据中心为项目路径、公共数据场景为obs地址
  --receptors.[N].add_hydrogen
    optional    boolean    body    增加氢原子
  --receptors.[N].bounding_box.padding
    optional    number    body    填充
  --receptors.[N].docking_type
    optional    string    body    **参数解释**：
    对接类型。
    **约束限制**：
    不支持
    **取值范围**：
    - BLIND_DOCKING：全局对接
    - POCKET_DOCKING：口袋对接
    **默认取值**：
    POCKET_DOCKING
  --receptors.[N].receptor.data
    optional    string    body    文件原始数据，仅数据源为RAW时提供
  --receptors.[N].receptor.format
    optional    string    body    文件格式，仅支持PDB，仅数据源为RAW时提供
  --receptors.[N].receptor.url
    optional    string    body    文件URL，当数据源为外部网络数据时为https地址；用户私有数据中心为项目路径、公共数据场景为obs地址
  --receptors.[N].reference_file.data
    optional    string    body    **参数解释**：
    文件原始数据。
    **约束限制**：
    仅数据源source为RAW时提供。
    **取值范围**：
    长度为[0-10000000]个字符。
    **默认取值**：
    不涉及
  --receptors.[N].reference_file.format
    optional    string    body    **参数解释**：
    文件格式。
    **约束限制**：
    仅数据源source为RAW时提供。
    **取值范围**：
    - PDB
    - SDF
    - MOL2
    - SMI
    - CSV
    **默认取值**：
    不涉及
  --receptors.[N].reference_file.source
    optional    string    body    受体的数据源：外部网络数据（如RCSB在线数据库）、用户私有数据中心、承载租户公共数据（含样例/公共库）
  --receptors.[N].reference_file.url
    optional    string    body    **参数解释**：
    文件URL。
    **约束限制**：
    当数据源source为外部网络数据时为https地址，为用户私有数据中心时为空间路径，为公共数据场景时为obs地址。
    **取值范围**：
    文件URL仅支持以.pdb、.sdf、.mol2、.smi、.csv结尾，长度为[1-2000]个字符。
    **默认取值**：
    不涉及
  --receptors.[N].remove_ion
    optional    boolean    body    去除受体中的离子
  --receptors.[N].remove_ligand
    optional    boolean    body    去除受体中的配体分子
  --receptors.[N].remove_water
    optional    boolean    body    去除受体中的水分子
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud eiHealth CreateDockingJob/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth CreateDockingJob/v1 --skeleton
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
    "engine": "AUTODOCK_VINA",
    "ligands": [
      {
        "count": 0,
        "ligand": {
          "data": "raw_data",
          "format": "PDB",
          "source": "EXTRANET",
          "url": "https://files.rcsb.org/download/1TQN.pdb"
        }
      }
    ],
    "receptors": [
      {
        "add_hydrogen": true,
        "bounding_box": {
          "center": [
            {}
          ],
          "padding": 0,
          "size": [
            {}
          ]
        },
        "docking_type": "POCKET_DOCKING",
        "receptor": {
          "data": "raw_data",
          "format": "PDB",
          "source": "EXTRANET",
          "url": "https://files.rcsb.org/download/1TQN.pdb"
        },
        "reference_file": {
          "data": "raw_data",
          "format": "PDB",
          "source": "EXTRANET",
          "url": "https://files.rcsb.org/download/1TQN.pdb"
        },
        "remove_ion": true,
        "remove_ligand": true,
        "remove_water": true
      }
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
hcloud eiHealth CreateDockingJob/v1 --cli-profile=profileName --cli-jsonInput=request.json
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
