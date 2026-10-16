# ListJobs

查询任务列表和详情，默认查询任务列表。

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/jobs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --end_time
    optional    string    query    查询结束时间，默认当前时间，格式为“yyyy-mm-ddThh:mm:ssZ”，且大于查询开始时间，时间跨度不超过30天。
    其中，T指某个时间的开始，Z指时区偏移量。
  --id
    optional    string    query    任务ID。
  --limit
    optional    integer    query    查询记录数。取值 10 20 50 ，默认为50。
  --name
    optional    string    query    任务名称。对应取值如下：
    - "CreateInstance"：创建实例
    - "RestoreNewInstance"：恢复到新实例
    - "EnlargeInstance"：扩容实例
    - "ReduceInstance"：缩容实例
    - "RestartInstance"：重启实例
    - "RestartNode"：重启节点
    - "EnlargeInstanceVolume"：扩容实例磁盘
    - "ReduceInstanceVolume"：缩容实例磁盘
    - "ResizeInstance"：规格变更实例
    - "UpgradeDbVersion"：升级数据库版本
    - "BindPublicIP"：绑定公网IP
    - "UnbindPublicIP"：解绑公网IP
    - "DeleteInstance"：删除实例
    - "EnlargeInstanceColdVolume"：扩容实例冷存储
    - "AddInstanceColdVolume"：增加实例冷存储
    - "ModifySecurityGroup"：修改安全组
    
    - "ModifyPort"：修改端口
    - "ConstructDisasterRecovery"：构造容灾关系
    - "DeConstructDisasterRecovery"：解除容灾关系
    - "SwitchOverDisasterRecovery"：切换容灾关系
    - "BuildBiActiveInstance"：构建双活实例
    - "ReleaseBiActiveInstance"：解除双活实例关系
    - "BackupInstance"：备份实例
  --offset
    optional    integer    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
  --start_time
    optional    string    query    查询开始时间，默认当前时间往前30天，格式为“yyyy-mm-ddThh:mm:ssZ”。
    其中，T指某个时间的开始，Z指时区偏移量
  --status
    optional    string    query    任务状态： 取值为“Running”为执行中； 取值为“Completed”为完成； 取值为“Failed” 为失败。
```

## 请求示例

1. 执行 `hcloud GaussDBforNoSQL ListJobs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforNoSQL ListJobs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "start_time": "value",
    "status": "value"
  }
}
```

```bash
hcloud GaussDBforNoSQL ListJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  jobs.[N].id
    string    任务ID
  jobs.[N].name
    string    任务名称。
  jobs.[N].status
    string    任务执行状态。
    取值：
    Running：表示任务正在执行。
    Completed：表示任务执行成功。
    Failed：表示任务执行失败。
    
    枚举值：
    Running
    Completed
    Failed
  jobs.[N].start_time
    string    创建时间，格式为“yyyy-mm-ddThh:mm:ssZ”。
    
    其中，T指某个时间的开始；Z指时区偏移量[，例如北京时间偏移显示为+0800。](tag:hc)
  jobs.[N].end_time
    string    结束时间，格式为“yyyy-mm-ddThh:mm:ssZ”。
    
    其中，T指某个时间的开始；Z指时区偏移量[，例如北京时间偏移显示为+0800。](tag:hc)
  jobs.[N].progress
    string    任务执行进度。
    > 执行中状态才返回执行进度，例如“60%”，表示任务执行进度为60%，否则返回“”。
  jobs.[N].instance.id
    string    实例ID。
  jobs.[N].instance.name
    string    实例名称。
  jobs.[N].fail_reason
    string    任务执行失败时的错误信息。
  total_count
    integer    任务列表总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "jobs": [
    {
      "end_time": "2023-09-12T06:44:03+0000",
      "fail_reason": "",
      "id": "6f85e061-04dd-42e7-86d6-d3b1e40aac2e",
      "instance": {
        "id": "27a045b6bf9e46f691f81366d398cb04in06",
        "name": "nosql-12f5"
      },
      "name": "CreateCassandra",
      "progress": "14%",
      "start_time": "2023-09-12T06:44:01+0000",
      "status": "Running"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
