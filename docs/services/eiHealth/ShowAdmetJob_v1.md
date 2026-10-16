# ShowAdmetJob

查询分子属性预测作业详情

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/eihealth-projects/{{eihealth_project_id}}/drug-jobs/admet/{{job_id}}`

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
hcloud eiHealth ShowAdmetJob/v1 --cli-profile=profileName --project_id=value --eihealth_project_id=value --job_id=value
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
  molecule_file.file.source
    string    文件来源，支持用户私有数据中心、公共数据和源数据
  molecule_file.file.url
    string    文件URL，用户私有数据中心为项目路径、公共数据场景为obs地址
  molecule_file.file.format
    string    文件格式，支持PDB、SDF、MOL2、SMI，仅数据源为RAW时提供
  molecule_file.file.data
    string    文件原始数据，仅数据源为RAW时提供
  molecule_file.count
    integer    分子个数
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
  save_fingerprint
    boolean    是否输出表征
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
    "type": "ADMET",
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
  "job_result": {
    "failed_count": 1,
    "total_count": 10
  },
  "molecule_file": {
    "count": 1000,
    "file": {
      "source": "PRIVATE",
      "url": "project:/dir/file"
    }
  },
  "save_fingerprint": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
