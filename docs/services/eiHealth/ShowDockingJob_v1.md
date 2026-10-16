# ShowDockingJob

查询分子对接作业详情

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/eihealth-projects/{{eihealth_project_id}}/drug-jobs/docking/{{job_id}}`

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
hcloud eiHealth ShowDockingJob/v1 --cli-profile=profileName --project_id=value --eihealth_project_id=value --job_id=value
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
  receptors.[N].receptor.source
    string    受体的数据源：外部网络数据（如RCSB在线数据库）、用户私有数据中心、承载租户公共数据（含样例/公共库）
  receptors.[N].receptor.url
    string    文件URL，当数据源为外部网络数据时为https地址；用户私有数据中心为项目路径、公共数据场景为obs地址
  receptors.[N].receptor.format
    string    文件格式，仅支持PDB，仅数据源为RAW时提供
  receptors.[N].receptor.data
    string    文件原始数据，仅数据源为RAW时提供
  receptors.[N].bounding_box.center.[N]
    array<number>    口袋中心坐标； x, y, z轴的坐标
  receptors.[N].bounding_box.size.[N]
    array<number>    口袋尺寸大小；  x, y, z轴的大小
  receptors.[N].bounding_box.padding
    number    填充
  receptors.[N].remove_ion
    boolean    去除受体中的离子
  receptors.[N].remove_water
    boolean    去除受体中的水分子
  receptors.[N].remove_ligand
    boolean    去除受体中的配体分子
  receptors.[N].add_hydrogen
    boolean    增加氢原子
  receptors.[N].docking_type
    string    **参数解释**：
    对接类型。
    **约束限制**：
    不支持
    **取值范围**：
    - BLIND_DOCKING：全局对接
    - POCKET_DOCKING：口袋对接
    **默认取值**：
    POCKET_DOCKING
  receptors.[N].reference_file.source
    string    受体的数据源：外部网络数据（如RCSB在线数据库）、用户私有数据中心、承载租户公共数据（含样例/公共库）
  receptors.[N].reference_file.url
    string    **参数解释**：
    文件URL。
    **约束限制**：
    当数据源source为外部网络数据时为https地址，为用户私有数据中心时为空间路径，为公共数据场景时为obs地址。
    **取值范围**：
    文件URL仅支持以.pdb、.sdf、.mol2、.smi、.csv结尾，长度为[1-2000]个字符。
    **默认取值**：
    不涉及
  receptors.[N].reference_file.format
    string    **参数解释**：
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
  receptors.[N].reference_file.data
    string    **参数解释**：
    文件原始数据。
    **约束限制**：
    仅数据源source为RAW时提供。
    **取值范围**：
    长度为[0-10000000]个字符。
    **默认取值**：
    不涉及
  ligands.[N].ligand.source
    string    受体的数据源：外部网络数据（如RCSB在线数据库）、用户私有数据中心、承载租户公共数据（含样例/公共库）
  ligands.[N].ligand.url
    string    文件URL，当数据源为外部网络数据时为https地址；用户私有数据中心为项目路径、公共数据场景为obs地址
  ligands.[N].ligand.format
    string    文件格式，支持PDB、SDF、MOL2、SMI，仅数据源为RAW时提供
  ligands.[N].ligand.data
    string    文件原始数据，仅数据源为RAW时提供
  ligands.[N].count
    integer    计算个数
  engine
    string    引擎
  job_result.total_count
    integer    输入总数
  job_result.failed_count
    integer    失败个数
  job_result.sub_tasks_duration.[N]
    array<number>    运行时长（秒）。
  job_result.num_molecules
    integer    **参数解释**：
    分子聚类任务中的分子总数。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  job_result.success_count
    integer    **参数解释**：
    聚类成功的分子数。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  part_failed_reason.[N].reason
    string    失败原因
  part_failed_reason.[N].count
    integer    失败数量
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
    "status": "FINISHED",
    "type": "OPTIMIZATION",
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
  "engine": "AUTODOCK_VINA",
  "job_result": {
    "failed_count": 1,
    "total_count": 10
  },
  "ligands": [
    {
      "count": 100,
      "ligand": {
        "source": "PRIVATE",
        "url": "project:/dir/file"
      }
    }
  ],
  "receptors": [
    {
      "bounding_box": {
        "center": [
          0,
          0,
          0
        ],
        "size": [
          10,
          10,
          10
        ]
      },
      "receptor": {
        "source": "PRIVATE",
        "url": "project:/dir/file"
      },
      "remove_ion": false,
      "remove_ligand": false,
      "remove_water": true
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
