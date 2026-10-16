# ListImmediateJobs

获取即时任务列表。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/immediate-jobs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --end_time
    optional    string    query    结束时间，格式为"yyyy-mm-ddThh:mm:ssZ"。 其中，T指某个时间的开始；Z指时区偏移量，例如偏移1个小时显示为+0100。
  --job_id
    optional    string    query    任务ID。
  --job_name
    optional    string    query    任务名称。取值有：
     - "CreateGaussDBforMySQLInstance"表示创建实例。
     - "RestoreGaussDBforMySQLNewInstance"表示恢复新实例。
     - "AddGaussDBforMySQLNodes"表示添加节点。
     - "DeleteGaussDBforMySQLNode"表示删除节点。
     - "RebootGaussDBforMySQLInstance"表示重启实例。
     - "ModifyGaussDBforMySQLPort"表示修改实例端口。
     - "ModifyGaussDBforMySQLSecurityGroup"表示修改实例安全组。
     - "ResizeGaussDBforMySQLFlavor"表示实例规格变更。
     - "SwitchoverGaussDBforMySQLMasterNode"表示只读升主。
     - "GaussDBforMySQLBindEIP"表示绑定弹性公网IP。
     - "GaussDBforMySQLUnbindEIP"表示解绑弹性公网IP。
     - "RenameGaussDBforMySQLInstance"表示修改实例名称。
     - "DeleteGaussDBforMySQLInstance"表示删除实例集群。
     - "UpgradeGaussDBforMySQLDatabaseVersion"表示版本升级。
     - "EnlargeGaussDBforMySQLProxy"表示实例的数据库代理节点扩容。
     - "OpenGaussDBforMySQLProxy"表示开启实例的数据库代理。
     - "CloseGaussDBforMySQLProxy"表示关闭实例的数据库代理。
     - "GaussdbforMySQLModifyProxyIp"表示修改数据库代理ip。
     - "ScaleGaussDBforMySQLProxy"表示实例的数据库代理节点规格变更。
     - "GaussDBforMySQLModifyInstanceMetricExtend"表示实例秒级监控。
     - "GaussDBforMySQLModifyInstanceDataVip"表示修改实例数据Vip。
     - "GaussDBforMySQLSwitchSSL"表示切换实例SSL开关。
     - "GaussDBforMySQLModifyProxyConsist"表示修改代理一致性。
     - "GaussDBforMySQLModifyProxyWeight"表示修改代理权重。
  --limit
    optional    string    query    查询记录数。默认为10，取值为10、20、50。
  --offset
    optional    string    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为1，必须为数字，不能为负数。
  --start_time
    optional    string    query    起始时间，格式为"yyyy-mm-ddThh:mm:ssZ"。 其中，T指某个时间的开始；Z指时区偏移量，例如偏移1个小时显示为+0100。
  --status
    optional    string    query    任务执行状态。
    取值：
    - 值为“Running”，表示任务正在执行。
    - 值为“Completed”，表示任务执行成功。
    - 值为“Failed”，表示任务执行失败。
    - 值为“Pending”，表示任务未执行。
```

## 请求示例

1. 执行 `hcloud GaussDB ListImmediateJobs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ListImmediateJobs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "job_id": "value",
    "job_name": "value",
    "limit": "value",
    "offset": "value",
    "start_time": "value",
    "status": "value"
  }
}
```

```bash
hcloud GaussDB ListImmediateJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  jobs.[N].instance_id
    string    实例ID。
  jobs.[N].instance_name
    string    实例名称。
  jobs.[N].instance_status
    string    实例状态。
    取值：
    - 值为“createfail”，表示实例创建失败。
    - 值为“creating”，表示实例创建中。
    - 值为“normal”，表示实例正常。
    - 值为“abnormal”，表示实例异常。
    - 值为“deleted”，表示实例已删除。
  jobs.[N].job_id
    string    任务ID。
  jobs.[N].order_id
    string    订单ID。
  jobs.[N].job_name
    string    任务名称。取值有：
       - "CreateGaussDBforMySQLInstance"表示创建实例。
       - "RestoreGaussDBforMySQLNewInstance"表示恢复新实例。
       - "AddGaussDBforMySQLNodes"表示添加节点。
       - "DeleteGaussDBforMySQLNode"表示删除节点。
       - "RebootGaussDBforMySQLInstance"表示重启实例。
       - "ModifyGaussDBforMySQLPort"表示修改实例端口。
       - "ModifyGaussDBforMySQLSecurityGroup"表示修改实例安全组。
       - "ResizeGaussDBforMySQLFlavor"表示实例规格变更。
       - "SwitchoverGaussDBforMySQLMasterNode"表示只读升主。
       - "GaussDBforMySQLBindEIP"表示绑定弹性公网IP。
       - "GaussDBforMySQLUnbindEIP"表示解绑弹性公网IP。
       - "RenameGaussDBforMySQLInstance"表示修改实例名称。
       - "DeleteGaussDBforMySQLInstance"表示删除实例集群。
       - "UpgradeGaussDBforMySQLDatabaseVersion"表示版本升级。
       - "EnlargeGaussDBforMySQLProxy"表示实例的数据库代理节点扩容。
       - "OpenGaussDBforMySQLProxy"表示开启实例的数据库代理。
       - "CloseGaussDBforMySQLProxy"表示关闭实例的数据库代理。
       - "GaussdbforMySQLModifyProxyIp"表示修改数据库代理ip。
       - "ScaleGaussDBforMySQLProxy"表示实例的数据库代理节点规格变更。
       - "GaussDBforMySQLModifyInstanceMetricExtend"表示实例秒级监控。
       - "GaussDBforMySQLModifyInstanceDataVip"表示修改实例数据Vip。
       - "GaussDBforMySQLSwitchSSL"表示切换实例SSL开关。
       - "GaussDBforMySQLModifyProxyConsist"表示修改代理一致性。
       - "GaussDBforMySQLModifyProxyWeight"表示修改代理权重。
  jobs.[N].status
    string    任务执行状态。
    取值：
    - 值为“Pending”，表示延时任务，未执行。
    - 值为“Running”，表示任务正在执行。
    - 值为“Completed”，表示任务执行成功。
    - 值为“Failed”，表示任务执行失败。
  jobs.[N].process
    string    任务进度。
  jobs.[N].created_time
    string    任务创建时间。格式为"yyyy-mm-ddThh:mm:ssZ"。 其中，T指某个时间的开始；Z指时区偏移量，例如偏移1个小时显示为+0100。
  jobs.[N].ended_time
    string    任务结束时间。格式为"yyyy-mm-ddThh:mm:ssZ"。 其中，T指某个时间的开始；Z指时区偏移量，例如偏移1个小时显示为+0100。
  jobs.[N].fail_reason
    string    任务失败原因。
  jobs.[N].show_detail
    boolean    **参数解释**：
    
    是否支持通过[获取异步任务详情](https://support.huaweicloud.com/api-taurusdb/ShowTaskDetails.html)接口获取任务详情。
    
    **取值范围**：
    
    - true：是。
    - false：否。
  jobs.[N].extend_fields.{*}
    object    **参数解释**：
    
    任务扩展字段，默认null。
  total_count
    integer    任务总数。
  action_names.[N]
    array<string>    **参数解释**：
    
    支持筛选的任务名称。
    
    **取值范围**：
    
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "action_names": [
    "CreateGaussDBforMySQLInstance",
    "RestoreGaussDBforMySQLNewInstance",
    "AddGaussDBforMySQLNodes"
  ],
  "jobs": [
    {
      "created_time": "2018-08-06T10:41:14+0000",
      "ended_time": "2018-08-06T12:41:14+0000",
      "fail_reason": "Single task exception.",
      "instance_id": "ede953923f06448d9be8686ef0c1378ein07",
      "instance_name": "gauss-1234",
      "instance_status": "deleted",
      "job_id": "7155730b-a60b-4dc0-9f89-3f55897f29d6",
      "job_name": "CloseGaussDBforMySQLProxy",
      "order_id": "",
      "process": "",
      "show_detail": false,
      "status": "Completed"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
