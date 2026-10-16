# ShowOptmJob

查询分子优化作业详情

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/eihealth-projects/{{eihealth_project_id}}/drug-jobs/optimization/{{job_id}}`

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
    required    string    path    作业id
```

## 请求示例

```bash
hcloud eiHealth ShowOptmJob/v1 --cli-profile=profileName --project_id=value --eihealth_project_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  basic_info.id
    string    作业id
  basic_info.name
    string    作业的名称，取值范围：[1,63]，允许大小写字母、数字、以及特殊字符中划线(-)
  basic_info.eihealth_project_id
    string    **参数解释**：
    作业所属空间ID。
    **约束限制**：
    不涉及
    **取值范围**：
    长度为[1-63]个字符，允许大小写字母、数字、以及特殊字符中划线（-）。
    **默认取值**：
    不涉及
  basic_info.eihealth_project_name
    string    **参数解释**：
    作业所属空间名称。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  basic_info.upstream_job_info
    string    **参数解释**：
    上游作业信息。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  basic_info.labels.[N]
    array<string>    作业标签
  basic_info.status
    string    作业状态
  basic_info.type
    string    作业类型
  basic_info.create_time
    string    作业创建时间
  basic_info.finish_time
    string    作业结束时间
  basic_info.start_time
    string    作业开始时间
  basic_info.failed_message
    string    失败提示，当作业执行失败时会返回
  basic_info.user_name
    string    创建任务的用户名称
  basic_info.output_dir
    string    作业结果输出目录
  basic_info.expect_charge_num
    number    预估功能调用消耗次数
  basic_info.real_charge_num
    number    实际功能调用消耗次数
  basic_info.progress.overall
    number    整体进度
  basic_info.progress.estimated_finish_time
    integer    预计结束时间，毫秒
  smiles
    string    分子SMILES表达式
  molecule_file.source
    string    受体的数据源：外部网络数据（如RCSB在线数据库）、用户私有数据中心、承载租户公共数据（含样例/公共库）
  molecule_file.url
    string    文件URL，当数据源为外部网络数据时为https地址；用户私有数据中心为项目路径、公共数据场景为obs地址
  molecule_file.format
    string    文件格式，支持PDB、SDF、MOL2、SMI，仅数据源为RAW时提供
  molecule_file.data
    string    文件原始数据，仅数据源为RAW时提供
  num_trials
    integer    生成分子数量
  binding_site.name
    string    靶点名称，只能设置为target1或者target2。
  binding_site.receptor.source
    string    受体的数据源：外部网络数据（如RCSB在线数据库）、用户私有数据中心、承载租户公共数据（含样例/公共库）
  binding_site.receptor.url
    string    文件URL，当数据源为外部网络数据时为https地址；用户私有数据中心为项目路径、公共数据场景为obs地址
  binding_site.receptor.format
    string    文件格式，仅支持PDB，仅数据源为RAW时提供
  binding_site.receptor.data
    string    文件原始数据，仅数据源为RAW时提供
  binding_site.engine
    string    **参数解释**：
    引擎[，仅支持VINA，默认值为VINA](tag:hcs)[，支持DSDP、AUTODOCK_VINA，默认值为AUTODOCK_VINA](tag:hws)。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  binding_site.docking_type
    string    **参数解释**：
    对接类型[，仅支持POCKET_DOCKING](tag:hws)[，支持BLIND_DOCKING、POCKET_DOCKING](tag:hcs)。
    **约束限制**：
    不涉及
    **取值范围**：
    * POCKET_DOCKING：口袋对接
    * [BLIND_DOCKING：全局对接](tag:hcs)
    **默认取值**：
    POCKET_DOCKING
  binding_site.bounding_box.center.[N]
    array<number>    口袋中心坐标； x, y, z轴的坐标
  binding_site.bounding_box.size.[N]
    array<number>    口袋尺寸大小；  x, y, z轴的大小
  binding_site.bounding_box.padding
    number    填充
  binding_site.remove_ion
    boolean    去除受体中的离子
  binding_site.remove_water
    boolean    去除受体中的水分子
  binding_site.remove_ligand
    boolean    去除受体中的配体分子
  binding_site.add_hydrogen
    boolean    增加氢原子
  binding_sites.[N].name
    string    靶点名称，只能设置为target1或者target2。
  binding_sites.[N].receptor.source
    string    受体的数据源：外部网络数据（如RCSB在线数据库）、用户私有数据中心、承载租户公共数据（含样例/公共库）
  binding_sites.[N].receptor.url
    string    文件URL，当数据源为外部网络数据时为https地址；用户私有数据中心为项目路径、公共数据场景为obs地址
  binding_sites.[N].receptor.format
    string    文件格式，仅支持PDB，仅数据源为RAW时提供
  binding_sites.[N].receptor.data
    string    文件原始数据，仅数据源为RAW时提供
  binding_sites.[N].engine
    string    **参数解释**：
    引擎[，仅支持VINA，默认值为VINA](tag:hcs)[，支持DSDP、AUTODOCK_VINA，默认值为AUTODOCK_VINA](tag:hws)。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  binding_sites.[N].docking_type
    string    **参数解释**：
    对接类型[，仅支持POCKET_DOCKING](tag:hws)[，支持BLIND_DOCKING、POCKET_DOCKING](tag:hcs)。
    **约束限制**：
    不涉及
    **取值范围**：
    * POCKET_DOCKING：口袋对接
    * [BLIND_DOCKING：全局对接](tag:hcs)
    **默认取值**：
    POCKET_DOCKING
  binding_sites.[N].bounding_box.center.[N]
    array<number>    口袋中心坐标； x, y, z轴的坐标
  binding_sites.[N].bounding_box.size.[N]
    array<number>    口袋尺寸大小；  x, y, z轴的大小
  binding_sites.[N].bounding_box.padding
    number    填充
  binding_sites.[N].remove_ion
    boolean    去除受体中的离子
  binding_sites.[N].remove_water
    boolean    去除受体中的水分子
  binding_sites.[N].remove_ligand
    boolean    去除受体中的配体分子
  binding_sites.[N].add_hydrogen
    boolean    增加氢原子
  weak_constraints.[N].id
    string    自定义模型id，仅弱约束为模型时填写
  weak_constraints.[N].name
    string    属性名称
  weak_constraints.[N].type
    string    -
  weak_constraints.[N].bool
    boolean    属性约束类型bool的参数
  weak_constraints.[N].range.[N]
    array<number>    属性约束类型range的参数
  weak_constraints.[N].struct.structs.[N]
    array<string>    子结构SMILES
  weak_constraints.[N].struct.exclusive
    boolean    是否排除子结构
  weak_constraints.[N].struct.operator
    string    -
  weak_constraints.[N].quantiles.[N]
    array<number>    属性约束类型minimize和maximize的参数
  weak_constraints.[N].interaction.interactions.[N].binding_site
    string    靶点，只支持target1或target2。
  weak_constraints.[N].interaction.interactions.[N].type
    string    相互作用力类型：氢键、疏水作用、盐桥、π-π堆积、π-阳离子
  weak_constraints.[N].interaction.interactions.[N].amino_acid
    string    氨基酸
  weak_constraints.[N].interaction.exclusive
    boolean    是否排除指定的约束作用力
  weak_constraints.[N].interaction.operator
    string    -
  strong_constraints.[N].id
    string    自定义模型id，仅强约束为模型时填写
  strong_constraints.[N].name
    string    属性名称
  strong_constraints.[N].type
    string    -
  strong_constraints.[N].bool
    boolean    属性约束类型bool的参数
  strong_constraints.[N].range.[N]
    array<number>    属性约束类型range的参数
  strong_constraints.[N].struct.structs.[N]
    array<string>    子结构SMILES
  strong_constraints.[N].struct.exclusive
    boolean    是否排除子结构
  strong_constraints.[N].struct.operator
    string    -
  strong_constraints.[N].interaction.interactions.[N].binding_site
    string    靶点，只支持target1或target2。
  strong_constraints.[N].interaction.interactions.[N].type
    string    相互作用力类型：氢键、疏水作用、盐桥、π-π堆积、π-阳离子
  strong_constraints.[N].interaction.interactions.[N].amino_acid
    string    氨基酸
  strong_constraints.[N].interaction.exclusive
    boolean    是否排除指定的约束作用力
  strong_constraints.[N].interaction.operator
    string    -
  sampler_mixin_weight
    number    初始化采样权重
  base_model.id
    string    基模型id
  base_model.name
    string    基模型名称
  models.[N].id
    string    模型ID
  models.[N].task_id
    string    任务ID
  models.[N].name
    string    模型名称
  models.[N].creator
    string    模型创建者
  models.[N].type
    string    模型类型
  models.[N].value_range.lower
    number    值域下限
  models.[N].value_range.upper
    number    值域上限
  models.[N].description
    string    模型描述信息
  cluster_result.method
    string    分子聚类方法
  cluster_result.output_dir
    string    分子聚类输出结果
  cluster_result.status
    string    作业结果信息
  cluster_result.failed_reasons.[N].reason
    string    失败原因
  cluster_result.failed_reasons.[N].count
    integer    失败数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "basic_info": {
    "create_time": "2021-01-30T02:34:36Z",
    "expect_charge_num": 1,
    "failed_message": "null",
    "finish_time": "2021-01-30T02:53:26Z",
    "id": "baabcb56-5bb6-11eb-8a0d-fa163e3ddba1",
    "labels": [
      "labelA",
      "labelB"
    ],
    "name": "demo-job",
    "output_dir": "job-analysis/job-name",
    "real_charge_num": 1,
    "start_time": "2021-01-30T02:34:37Z",
    "status": "FINISHED",
    "type": "OPTIMIZATION",
    "user_name": "demo-user-name"
  },
  "binding_site": {
    "bounding_box": {
      "center": [
        0,
        0,
        0
      ],
      "size": [
        500,
        500,
        500
      ]
    },
    "name": "binding_name",
    "receptor": {
      "source": "PRIVATE",
      "url": "project:/test.pdb"
    },
    "remove_ion": false,
    "remove_ligand": true,
    "remove_water": false
  },
  "num_trials": 500,
  "smiles": "string",
  "strong_constraints": [
    {
      "name": "cs2",
      "range": [
        0,
        1
      ],
      "type": "range"
    }
  ],
  "weak_constraints": [
    {
      "bool": true,
      "name": "cs1",
      "type": "bool"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
