# ShowJobStatus

查询job的执行状态。
对于创建保护组、删除保护组、创建保护实例、删除保护实例、创建复制对、删除复制对等异步API，命令下发后，会返回job_id，通过job_id可以查询任务的执行状态。

- 云服务：SDRS（SDRS）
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
    required    string    path    job ID
```

## 请求示例

```bash
hcloud SDRS ShowJobStatus --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    Job的状态。
    SUCCESS：成功。
    RUNNING：运行中。
    FAIL：失败。
    INIT：正在初始化。
  entities.replication_pair_id
    string    复制对ID
  entities.volume_ids
    string    组成复制对的云硬盘ID
  entities.server_group_id
    string    保护组ID
  entities.protected_instance_id
    string    保护实例ID
  entities.native_server_id
    string    容灾站点服务器ID
  entities.nic_id
    string    网卡ID
  entities.sub_jobs.[N].status
    string    Job的状态。
    SUCCESS：成功。
    RUNNING：运行中。
    FAIL：失败。
    INIT：正在初始化。
  entities.sub_jobs.[N].entities.replication_pair_id
    string    复制对ID
  entities.sub_jobs.[N].entities.volume_ids
    string    组成复制对的云硬盘ID
  entities.sub_jobs.[N].entities.server_group_id
    string    保护组ID
  entities.sub_jobs.[N].entities.protected_instance_id
    string    保护实例ID
  entities.sub_jobs.[N].entities.native_server_id
    string    容灾站点服务器ID
  entities.sub_jobs.[N].entities.nic_id
    string    网卡ID
  entities.sub_jobs.[N].job_id
    string    Job ID。
  entities.sub_jobs.[N].job_type
    string    Job的类型。createProtectionGroupNoCG：创建保护组。deleteProtectionGroupNoCG：删除保护组。startProtectionGroupNoCG ：保护组开始保护。reprotectProtectionGroupNoCG ：保护组重保护。stopProtectionGroupNoCG ：保护组停止保护。failoverProtectionGroupNoCG  ：保护组故障切换。reverseProtectionGroupNoCG：保护组切换。createProtectedInstanceNoCG：创建保护实例。deleteProtectedInstanceNoCG：删除保护实例。attachReplicationPairNew：保护实例挂载复制对。detachReplicationPairNew：保护实例卸载复制对。addNicNew：保护实例添加网卡。deleteNicNew：保护实例删除网卡。resizeProtectedInstanceNew：保护实例变更规格。createReplicationPairNoCG：创建复制对。deleteReplicationPairNoCG：删除复制对。expandReplicationPairNew：复制对扩容。createDisasterRecoveryDrill：创建容灾演练。deleteDisasterRecoveryDrill：删除容灾演练。
  entities.sub_jobs.[N].begin_time
    string    开始时间。默认格式为："yyyy-MM-dd'T'HH:mm:ss.SSSZ"，例："2019-04-01T12:00:00.000Z"。
  entities.sub_jobs.[N].end_time
    string    结束时间。默认格式为："yyyy-MM-dd'T'HH:mm:ss.SSSZ"，例："2019-04-01T12:00:00.000Z"。
  entities.sub_jobs.[N].error_code
    string    Job执行失败时的错误码。
  entities.sub_jobs.[N].fail_reason
    string    Job执行失败时的错误原因。
  job_id
    string    Job ID。
  job_type
    string    Job的类型。createProtectionGroupNoCG：创建保护组。deleteProtectionGroupNoCG：删除保护组。startProtectionGroupNoCG ：保护组开始保护。reprotectProtectionGroupNoCG ：保护组重保护。stopProtectionGroupNoCG ：保护组停止保护。failoverProtectionGroupNoCG  ：保护组故障切换。reverseProtectionGroupNoCG：保护组切换。createProtectedInstanceNoCG：创建保护实例。deleteProtectedInstanceNoCG：删除保护实例。attachReplicationPairNew：保护实例挂载复制对。detachReplicationPairNew：保护实例卸载复制对。addNicNew：保护实例添加网卡。deleteNicNew：保护实例删除网卡。resizeProtectedInstanceNew：保护实例变更规格。createReplicationPairNoCG：创建复制对。deleteReplicationPairNoCG：删除复制对。expandReplicationPairNew：复制对扩容。createDisasterRecoveryDrill：创建容灾演练。deleteDisasterRecoveryDrill：删除容灾演练。
  begin_time
    string    开始时间。默认格式为："yyyy-MM-dd'T'HH:mm:ss.SSSZ"，例："2019-04-01T12:00:00.000Z"。
  end_time
    string    结束时间。默认格式为："yyyy-MM-dd'T'HH:mm:ss.SSSZ"，例："2019-04-01T12:00:00.000Z"。
  error_code
    string    Job执行失败时的错误码。
  fail_reason
    string    Job执行失败时的错误原因。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "begin_time": "2018-04-19T01:55:30.443Z",
  "end_time": "2018-04-19T01:55:45.493Z",
  "entities": {
    "server_group_id": "a59d008e-4bad-4bf3-9b17-6cc25e7da483"
  },
  "error_code": null,
  "fail_reason": null,
  "job_id": "0000000062db92d70162db9d200f000a",
  "job_type": "createProtectionGroupNoCG",
  "status": "SUCCESS"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
