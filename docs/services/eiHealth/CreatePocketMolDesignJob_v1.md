# CreatePocketMolDesignJob

创建靶点口袋分子设计作业

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/eihealth-projects/{{eihealth_project_id}}/drug-jobs/pocket-mol-design`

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
  --receptor.file.source
    required    string    body    受体的数据源：外部网络数据（如RCSB在线数据库）、用户私有数据中心、承载租户公共数据（含样例/公共库）
  --base_model_id
    optional    string    body    **参数解释**：
    基模型ID。
    **约束限制**：
    当optimization_mode为generation时，可选择PanguDrug3D、Lingo3DMol，当为其他方式时，仅可选择可选择PanguDrug3D。
    **取值范围**：
    - PanguDrug3D
    - Lingo3DMol
    **默认取值**：
    不涉及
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
  --ligands.[N].data
    optional    string    body    文件原始数据，仅数据源为RAW时提供
  --ligands.[N].edited.data
    optional    string    body    文件原始数据，仅数据源为RAW时提供
  --ligands.[N].edited.format
    optional    string    body    文件格式，仅支持CIF
  --ligands.[N].edited.source
    optional    string    body    文件来源，仅支持RAW
  --ligands.[N].format
    optional    string    body    文件格式，支持PDB、SDF、MOL2、SMI，仅数据源为RAW时提供
  --ligands.[N].label_sites.coordinate.[N].[N]
    optional    array<number>    body    位点三维坐标
  --ligands.[N].label_sites.index.[N]
    optional    array<integer>    body    索引
  --ligands.[N].label_sites.name.[N]
    optional    array<string>    body    标记位点名称
  --ligands.[N].name
    optional    string    body    原始配体名称，仅RAW类型时用于配体名称标识
  --ligands.[N].source
    optional    string    body    受体的数据源：外部网络数据（如RCSB在线数据库）、用户私有数据中心、承载租户公共数据（含样例/公共库）
  --ligands.[N].url
    optional    string    body    文件URL，当数据源为外部网络数据时为https地址；用户私有数据中心为项目路径、公共数据场景为obs地址
  --model_ids.[N]
    optional    array<string>    body    模型id列表
  --molecular_weight.[N]
    optional    array<integer>    body    分子量范围
  --num_trials
    optional    integer    body    生成分子数量
  --optimization_mode
    optional    string    body    靶点口袋分子设计模式：支持从头生成、侧链修饰、骨架跃迁、片段生长。
  --receptor.add_hydrogen
    optional    boolean    body    增加氢原子
  --receptor.bounding_box.center.[N]
    optional    array<number>    body    口袋中心坐标； x, y, z轴的坐标
  --receptor.bounding_box.padding
    optional    number    body    填充
  --receptor.bounding_box.size.[N]
    optional    array<number>    body    口袋尺寸大小；  x, y, z轴的大小
  --receptor.file.data
    optional    string    body    文件原始数据，仅数据源为RAW时提供
  --receptor.file.format
    optional    string    body    文件格式，仅支持PDB，仅数据源为RAW时提供
  --receptor.file.url
    optional    string    body    文件URL，当数据源为外部网络数据时为https地址；用户私有数据中心为项目路径、公共数据场景为obs地址
  --receptor.remove_ion
    optional    boolean    body    去除受体中的离子
  --receptor.remove_ligand
    optional    boolean    body    去除受体中的配体分子
  --receptor.remove_water
    optional    boolean    body    去除受体中的水分子
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud eiHealth CreatePocketMolDesignJob/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth CreatePocketMolDesignJob/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "base_model_id": "PanguDrug3D",
    "basic_info": {
      "labels": [
        {}
      ],
      "name": "demo-job",
      "upstream_job_info": "{\"job_id\":\"demo-job-id\",\"job_name\":\"demo-job-name\"}"
    },
    "ligands": [
      {
        "data": "raw_data",
        "edited": {
          "data": "raw_data",
          "format": "CIF",
          "source": "RAW"
        },
        "format": "PDB",
        "label_sites": {
          "coordinate": [
            {}
          ],
          "index": [
            {}
          ],
          "name": [
            {}
          ]
        },
        "name": "LIG::0",
        "source": "EXTRANET",
        "url": "https://files.rcsb.org/download/1TQN.pdb"
      }
    ],
    "model_ids": [
      {}
    ],
    "molecular_weight": [
      {}
    ],
    "num_trials": 0,
    "optimization_mode": "generation",
    "receptor": {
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
      "file": {
        "data": "raw_data",
        "format": "PDB",
        "source": "EXTRANET",
        "url": "https://files.rcsb.org/download/1TQN.pdb"
      },
      "remove_ion": true,
      "remove_ligand": true,
      "remove_water": true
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
hcloud eiHealth CreatePocketMolDesignJob/v1 --cli-profile=profileName --cli-jsonInput=request.json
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
