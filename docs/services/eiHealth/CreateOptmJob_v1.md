# CreateOptmJob

创建分子优化作业

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/eihealth-projects/{{eihealth_project_id}}/drug-jobs/optimization`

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
  --base_model_id
    optional    string    body    基模型id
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
  --binding_site.add_hydrogen
    optional    boolean    body    增加氢原子
  --binding_site.bounding_box.center.[N]
    optional    array<number>    body    口袋中心坐标； x, y, z轴的坐标
  --binding_site.bounding_box.padding
    optional    number    body    填充
  --binding_site.bounding_box.size.[N]
    optional    array<number>    body    口袋尺寸大小；  x, y, z轴的大小
  --binding_site.docking_type
    optional    string    body    **参数解释**：
    对接类型[，仅支持POCKET_DOCKING](tag:hws)[，支持BLIND_DOCKING、POCKET_DOCKING](tag:hcs)。
    **约束限制**：
    不涉及
    **取值范围**：
    * POCKET_DOCKING：口袋对接
    * [BLIND_DOCKING：全局对接](tag:hcs)
    **默认取值**：
    POCKET_DOCKING
  --binding_site.engine
    optional    string    body    **参数解释**：
    引擎[，仅支持VINA，默认值为VINA](tag:hcs)[，支持DSDP、AUTODOCK_VINA，默认值为AUTODOCK_VINA](tag:hws)。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --binding_site.name
    optional    string    body    靶点名称，只能设置为target1或者target2。
  --binding_site.receptor.data
    optional    string    body    文件原始数据，仅数据源为RAW时提供
  --binding_site.receptor.format
    optional    string    body    文件格式，仅支持PDB，仅数据源为RAW时提供
  --binding_site.receptor.source
    optional    string    body    受体的数据源：外部网络数据（如RCSB在线数据库）、用户私有数据中心、承载租户公共数据（含样例/公共库）
  --binding_site.receptor.url
    optional    string    body    文件URL，当数据源为外部网络数据时为https地址；用户私有数据中心为项目路径、公共数据场景为obs地址
  --binding_site.remove_ion
    optional    boolean    body    去除受体中的离子
  --binding_site.remove_ligand
    optional    boolean    body    去除受体中的配体分子
  --binding_site.remove_water
    optional    boolean    body    去除受体中的水分子
  --binding_sites.[N].add_hydrogen
    optional    boolean    body    增加氢原子
  --binding_sites.[N].bounding_box.center.[N]
    optional    array<number>    body    口袋中心坐标； x, y, z轴的坐标
  --binding_sites.[N].bounding_box.padding
    optional    number    body    填充
  --binding_sites.[N].bounding_box.size.[N]
    optional    array<number>    body    口袋尺寸大小；  x, y, z轴的大小
  --binding_sites.[N].docking_type
    optional    string    body    **参数解释**：
    对接类型[，仅支持POCKET_DOCKING](tag:hws)[，支持BLIND_DOCKING、POCKET_DOCKING](tag:hcs)。
    **约束限制**：
    不涉及
    **取值范围**：
    * POCKET_DOCKING：口袋对接
    * [BLIND_DOCKING：全局对接](tag:hcs)
    **默认取值**：
    POCKET_DOCKING
  --binding_sites.[N].engine
    optional    string    body    **参数解释**：
    引擎[，仅支持VINA，默认值为VINA](tag:hcs)[，支持DSDP、AUTODOCK_VINA，默认值为AUTODOCK_VINA](tag:hws)。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --binding_sites.[N].name
    optional    string    body    靶点名称，只能设置为target1或者target2。
  --binding_sites.[N].receptor.data
    optional    string    body    文件原始数据，仅数据源为RAW时提供
  --binding_sites.[N].receptor.format
    optional    string    body    文件格式，仅支持PDB，仅数据源为RAW时提供
  --binding_sites.[N].receptor.source
    optional    string    body    受体的数据源：外部网络数据（如RCSB在线数据库）、用户私有数据中心、承载租户公共数据（含样例/公共库）
  --binding_sites.[N].receptor.url
    optional    string    body    文件URL，当数据源为外部网络数据时为https地址；用户私有数据中心为项目路径、公共数据场景为obs地址
  --binding_sites.[N].remove_ion
    optional    boolean    body    去除受体中的离子
  --binding_sites.[N].remove_ligand
    optional    boolean    body    去除受体中的配体分子
  --binding_sites.[N].remove_water
    optional    boolean    body    去除受体中的水分子
  --model_ids.[N]
    optional    array<string>    body    模型id列表
  --molecule_file.data
    optional    string    body    文件原始数据，仅数据源为RAW时提供
  --molecule_file.format
    optional    string    body    文件格式，支持PDB、SDF、MOL2、SMI，仅数据源为RAW时提供
  --molecule_file.source
    optional    string    body    受体的数据源：外部网络数据（如RCSB在线数据库）、用户私有数据中心、承载租户公共数据（含样例/公共库）
  --molecule_file.url
    optional    string    body    文件URL，当数据源为外部网络数据时为https地址；用户私有数据中心为项目路径、公共数据场景为obs地址
  --num_trials
    optional    integer    body    生成分子数量
  --sampler_mixin_weight
    optional    number    body    初始化采样权重，参数范围(0.5, 1)，不包含0.5和1，默认为0.6
  --smiles
    optional    string    body    分子SMILES表达式
  --strong_constraints.[N].bool
    optional    boolean    body    属性约束类型bool的参数
  --strong_constraints.[N].id
    optional    string    body    自定义模型id，仅强约束为模型时填写
  --strong_constraints.[N].interaction.exclusive
    optional    boolean    body    是否排除指定的约束作用力
  --strong_constraints.[N].interaction.interactions.[N].amino_acid
    optional    string    body    氨基酸
  --strong_constraints.[N].interaction.interactions.[N].binding_site
    optional    string    body    靶点，只支持target1或target2。
  --strong_constraints.[N].interaction.interactions.[N].type
    optional    string    body    相互作用力类型：氢键、疏水作用、盐桥、π-π堆积、π-阳离子
  --strong_constraints.[N].interaction.operator
    optional    string    body    -
  --strong_constraints.[N].name
    optional    string    body    属性名称
  --strong_constraints.[N].range.[N]
    optional    array<number>    body    属性约束类型range的参数
  --strong_constraints.[N].struct.exclusive
    optional    boolean    body    是否排除子结构
  --strong_constraints.[N].struct.operator
    optional    string    body    -
  --strong_constraints.[N].struct.structs.[N]
    optional    array<string>    body    子结构SMILES
  --strong_constraints.[N].type
    optional    string    body    -
  --weak_constraints.[N].bool
    optional    boolean    body    属性约束类型bool的参数
  --weak_constraints.[N].id
    optional    string    body    自定义模型id，仅弱约束为模型时填写
  --weak_constraints.[N].interaction.exclusive
    optional    boolean    body    是否排除指定的约束作用力
  --weak_constraints.[N].interaction.interactions.[N].amino_acid
    optional    string    body    氨基酸
  --weak_constraints.[N].interaction.interactions.[N].binding_site
    optional    string    body    靶点，只支持target1或target2。
  --weak_constraints.[N].interaction.interactions.[N].type
    optional    string    body    相互作用力类型：氢键、疏水作用、盐桥、π-π堆积、π-阳离子
  --weak_constraints.[N].interaction.operator
    optional    string    body    -
  --weak_constraints.[N].name
    optional    string    body    属性名称
  --weak_constraints.[N].quantiles.[N]
    optional    array<number>    body    属性约束类型minimize和maximize的参数
  --weak_constraints.[N].range.[N]
    optional    array<number>    body    属性约束类型range的参数
  --weak_constraints.[N].struct.exclusive
    optional    boolean    body    是否排除子结构
  --weak_constraints.[N].struct.operator
    optional    string    body    -
  --weak_constraints.[N].struct.structs.[N]
    optional    array<string>    body    子结构SMILES
  --weak_constraints.[N].type
    optional    string    body    -
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud eiHealth CreateOptmJob/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth CreateOptmJob/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "base_model_id": "pangu-drug-model",
    "basic_info": {
      "labels": [
        {}
      ],
      "name": "demo-job",
      "upstream_job_info": "{\"job_id\":\"demo-job-id\",\"job_name\":\"demo-job-name\"}"
    },
    "binding_site": {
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
      "engine": "AUTODOCK_VINA",
      "name": "target1",
      "receptor": {
        "data": "raw_data",
        "format": "PDB",
        "source": "EXTRANET",
        "url": "https://files.rcsb.org/download/1TQN.pdb"
      },
      "remove_ion": true,
      "remove_ligand": true,
      "remove_water": true
    },
    "binding_sites": [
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
        "engine": "AUTODOCK_VINA",
        "name": "target1",
        "receptor": {
          "data": "raw_data",
          "format": "PDB",
          "source": "EXTRANET",
          "url": "https://files.rcsb.org/download/1TQN.pdb"
        },
        "remove_ion": true,
        "remove_ligand": true,
        "remove_water": true
      }
    ],
    "model_ids": [
      {}
    ],
    "molecule_file": {
      "data": "raw_data",
      "format": "PDB",
      "source": "EXTRANET",
      "url": "https://files.rcsb.org/download/1TQN.pdb"
    },
    "num_trials": 500,
    "sampler_mixin_weight": 0.7,
    "smiles": "CN(C)CCN(C)C1=NC(OCC(F)(F)F)=C(NC2=NC=CC(=N2)C2=CN(C)C3=C2C=CC=C3)C=C1NC(=O)C=C",
    "strong_constraints": [
      {
        "bool": true,
        "id": "800c744f-0705-448e-bb90-d69b9d243152",
        "interaction": {
          "exclusive": true,
          "interactions": [
            {
              "amino_acid": "A:LEU:45",
              "binding_site": "target1",
              "type": "hydrogen_bond"
            }
          ],
          "operator": "or"
        },
        "name": "mw",
        "range": [
          {}
        ],
        "struct": {
          "exclusive": true,
          "operator": "or",
          "structs": [
            {}
          ]
        },
        "type": "bool"
      }
    ],
    "weak_constraints": [
      {
        "bool": true,
        "id": "800c744f-0705-448e-bb90-d69b9d243152",
        "interaction": {
          "exclusive": true,
          "interactions": [
            {
              "amino_acid": "A:LEU:45",
              "binding_site": "target1",
              "type": "hydrogen_bond"
            }
          ],
          "operator": "or"
        },
        "name": "mw",
        "quantiles": [
          {}
        ],
        "range": [
          {}
        ],
        "struct": {
          "exclusive": true,
          "operator": "or",
          "structs": [
            {}
          ]
        },
        "type": "bool"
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
hcloud eiHealth CreateOptmJob/v1 --cli-profile=profileName --cli-jsonInput=request.json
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
