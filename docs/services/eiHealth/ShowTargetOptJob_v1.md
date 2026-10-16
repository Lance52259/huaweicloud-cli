# ShowTargetOptJob

查询靶点优化作业详情

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/eihealth-projects/{{eihealth_project_id}}/drug-jobs/target-optimization/{{job_id}}`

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
hcloud eiHealth ShowTargetOptJob/v1 --cli-profile=profileName --project_id=value --eihealth_project_id=value --job_id=value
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
  receptor.file.source
    string    受体的数据源：外部网络数据（如RCSB在线数据库）、用户私有数据中心、承载租户公共数据（含样例/公共库）
  receptor.file.url
    string    文件URL，当数据源为外部网络数据时为https地址；用户私有数据中心为项目路径、公共数据场景为obs地址
  receptor.file.format
    string    文件格式，仅支持PDB，仅数据源为RAW时提供
  receptor.file.data
    string    文件原始数据，仅数据源为RAW时提供
  receptor.balanced_charge
    boolean    是否平衡电荷
  receptor.water_model
    string    水模型, 支持选择spc, spce, tip3p, tip4p, tip5p
  receptor.force_field
    string    蛋白立场，支持选择amber03, amber94, amber96, amber99, amber99sb, amber99sb-ildn, amberGS, charmm27, oplsaa, gromos43a1, gromos43a2, gromos45a3, gromos53a5, gromos53a6, gromos54a7
  receptor.ion_type
    string    离子种类，支持选择NaCl、MgCl2、None，若设置了平衡电荷不支持选择None
  receptor.ion_concentration
    number    离子浓度，单位mol/L，若离子种类设置为None离子浓度不支持设置
  ligand.file.source
    string    受体的数据源：外部网络数据（如RCSB在线数据库）、用户私有数据中心、承载租户公共数据（含样例/公共库）
  ligand.file.url
    string    文件URL，当数据源为外部网络数据时为https地址；用户私有数据中心为项目路径、公共数据场景为obs地址
  ligand.file.format
    string    文件格式，支持PDB、SDF、MOL2，仅数据源为RAW时提供
  ligand.file.data
    string    文件原始数据，仅数据源为RAW时提供
  ligand.force_field
    string    配体力场, 支持选择gaff, gaff2
  md_params.timestep_size
    number    MD模拟的时间步长，单位fs，取值范围：大于0，小于等于5
  md_params.temperature
    number    MD模拟的温度，单位K
  md_params.step_params.energy_minimization_steps
    integer    能量最小化的步骤
  md_params.step_params.nvt
    number    等温等体步骤模拟的时长，单位ps
  md_params.step_params.npt
    number    等压等温步骤模拟的时长，单位ps
  md_params.step_params.simulation_time
    number    平衡步骤模拟的时长，单位ns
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
    "status": "FINISHED",
    "type": "OPTIMIZATION",
    "user_name": "demo-user-name"
  },
  "ligand": {
    "file": {
      "source": "PRIVATE",
      "url": "project:/dir/file"
    },
    "force_field": "gaff"
  },
  "md_params": {
    "step_params": {
      "energy_minimization_steps": 10000,
      "npt": 500,
      "nvt": 200,
      "simulation_time": 50
    },
    "temperature": 300,
    "timestep_size": 2
  },
  "receptor": {
    "balanced_charge": true,
    "file": {
      "source": "PRIVATE",
      "url": "project:/dir/file"
    },
    "force_field": "amber99sb",
    "ion_concentration": 0.15,
    "ion_type": "NaCl",
    "water_model": "tip3p"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
