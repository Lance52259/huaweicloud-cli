# ShowJobInfos

查询Job的执行状态。对于创建裸金属服务器物理机、挂卸卷等异步API，命令下发后，会返回job_id，通过job_id可以查询任务的执行状态

- 云服务：BMS（BMS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/jobs/{{job_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --job_id
    required    string    path    Job ID
```

## 请求示例

```bash
hcloud BMS ShowJobInfos --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    Job的状态。SUCCESS：成功RUNNING：运行中FAIL：失败INIT：正在初始化
  entities.server_id
    string    裸金属服务器相关操作显示server_id
  entities.nic_id
    string    网卡相关操作显示nic_id
  entities.sub_jobs_total
    integer    子任务数量。没有子任务时为0
  entities.sub_jobs.[N].status
    string    Job的状态。SUCCESS：成功RUNNING：运行中FAIL：失败INIT：正在初始化
  entities.sub_jobs.[N].entities.server_id
    string    裸金属服务器相关操作显示server_id
  entities.sub_jobs.[N].entities.nic_id
    string    网卡相关操作显示nic_id
  entities.sub_jobs.[N].entities.errorcode_message
    string    子任务执行失败的具体原因
  entities.sub_jobs.[N].job_id
    string    Job ID
  entities.sub_jobs.[N].job_type
    string    Job的类型，包含以下类型：baremetalSingleCreate：创建单个裸金属服务器；baremetalSingleOperate：修改单个裸金属服务器电源状态；baremetalAttachSingleVolume：挂载单个共享磁盘
  entities.sub_jobs.[N].begin_time
    string    开始时间。时间戳格式为ISO 8601，例如：2019-04-25T20:04:47.591Z
  entities.sub_jobs.[N].end_time
    string    结束时间。时间戳格式为ISO 8601，例如：2019-04-26T20:04:47.591Z
  entities.sub_jobs.[N].error_code
    string    Job执行失败时的错误码
  entities.sub_jobs.[N].fail_reason
    string    Job执行失败时的错误原因
  entities.sub_jobs.[N].message
    string    出现错误时，返回的错误消息
  entities.sub_jobs.[N].code
    string    出现错误时，返回的错误码
  job_id
    string    Job ID
  job_type
    string    Job的类型，包含以下类型：baremetalBatchCreate：批量创建裸金属服务器baremetalBatchOperate：批量修改裸金属服务器电源状态baremetalBatchCreate：批量创建裸金属服务器baremetalChangeOsVolumeBoot：切换快速发放裸金属服务器操作系统baremetalChangeOsLocalDisk：切换本地盘裸金属服务器操作系统baremetalVolumeBootReinstallOs：重装快速发放裸金属服务器操作系统baremetalReinstallOs：重装本地盘裸金属服务器操作系统baremetalAttachVolume：挂载单个磁盘baremetalDetachVolume：卸载单个磁盘baremetalBatchAttachVolume：裸金属服务器批量挂载共享磁盘
  begin_time
    string    开始时间。时间戳格式为ISO 8601，例如：2019-04-25T20:04:47.591Z
  end_time
    string    结束时间。时间戳格式为ISO 8601，例如：2019-04-26T20:04:47.591Z
  error_code
    string    Job执行失败时的错误码
  fail_reason
    string    Job执行失败时的错误原因
  message
    string    出现错误时，返回的错误消息
  code
    string    出现错误时，返回的错误码。错误码和其对应的含义请参考8.1-状态码。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "begin_time": "2019-04-25T20:04:34.604Z",
  "end_time": "2019-04-25T20:08:41.593Z",
  "entities": {
    "sub_jobs": [
      {
        "begin_time": "2019-04-25T20:04:47.591Z",
        "end_time": "2019-04-25T20:08:21.328Z",
        "entities": {
          "server_id": "bae51750-0089-41a1-9b18-5c777978ff6d"
        },
        "error_code": null,
        "fail_reason": null,
        "job_id": "2c9eb2c5544cbf6101544f0635672b60",
        "job_type": "baremetalSingleCreate",
        "status": "SUCCESS"
      }
    ],
    "sub_jobs_total": 1
  },
  "error_code": null,
  "fail_reason": null,
  "job_id": "2c9eb2c5544cbf6101544f0602af2b4f",
  "job_type": "baremetalBatchCreate",
  "status": "SUCCESS"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
