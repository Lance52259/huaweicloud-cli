# ShowPocketMolDesignJob

查询靶点口袋分子设计作业详情

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/eihealth-projects/{{eihealth_project_id}}/drug-jobs/pocket-mol-design/{{job_id}}`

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
hcloud eiHealth ShowPocketMolDesignJob/v1 --cli-profile=profileName --project_id=value --eihealth_project_id=value --job_id=value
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
  receptor.bounding_box.center.[N]
    array<number>    口袋中心坐标； x, y, z轴的坐标
  receptor.bounding_box.size.[N]
    array<number>    口袋尺寸大小；  x, y, z轴的大小
  receptor.bounding_box.padding
    number    填充
  receptor.remove_ion
    boolean    去除受体中的离子
  receptor.remove_water
    boolean    去除受体中的水分子
  receptor.remove_ligand
    boolean    去除受体中的配体分子
  receptor.add_hydrogen
    boolean    增加氢原子
  ligands.[N].source
    string    受体的数据源：外部网络数据（如RCSB在线数据库）、用户私有数据中心、承载租户公共数据（含样例/公共库）
  ligands.[N].url
    string    文件URL，当数据源为外部网络数据时为https地址；用户私有数据中心为项目路径、公共数据场景为obs地址
  ligands.[N].format
    string    文件格式，支持PDB、SDF、MOL2、SMI，仅数据源为RAW时提供
  ligands.[N].name
    string    原始配体名称，仅RAW类型时用于配体名称标识
  ligands.[N].data
    string    文件原始数据，仅数据源为RAW时提供
  ligands.[N].edited.source
    string    文件来源，仅支持RAW
  ligands.[N].edited.format
    string    文件格式，仅支持CIF
  ligands.[N].edited.data
    string    文件原始数据，仅数据源为RAW时提供
  ligands.[N].label_sites.index.[N]
    array<integer>    索引
  ligands.[N].label_sites.name.[N]
    array<string>    标记位点名称
  ligands.[N].label_sites.coordinate.[N].[N]
    array<number>    位点三维坐标
  num_trials
    integer    生成分子数量
  model_list.[N].id
    string    模型ID
  model_list.[N].task_id
    string    任务ID
  model_list.[N].name
    string    模型名称
  model_list.[N].creator
    string    模型创建者
  model_list.[N].type
    string    模型类型
  model_list.[N].value_range.lower
    number    值域下限
  model_list.[N].value_range.upper
    number    值域上限
  model_list.[N].description
    string    模型描述信息
  molecular_weight.[N]
    array<integer>    分子量范围
  optimization_mode
    string    靶点口袋分子设计模式：支持从头生成、侧链修饰、骨架跃迁、片段生长。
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
    "start_time": "2021-01-30T02:34:36Z",
    "status": "FINISHED",
    "type": "POCKE_MOL_DESIGN",
    "user_name": "demo-user-name"
  },
  "cluster_result": {
    "failed_reasons": [
      {
        "reason": "failed reason"
      },
      {
        "count": 1
      }
    ],
    "method": "hiq_mc",
    "output_dir": "project://bucket/path/to/task/dir/",
    "status": "finished"
  },
  "ligands": [
    {
      "source": "PRIVATE"
    },
    {
      "url": "project:/dir/file"
    }
  ],
  "receptor": {
    "file": {
      "source": "PRIVATE",
      "url": "project:/dir/file"
    }
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
