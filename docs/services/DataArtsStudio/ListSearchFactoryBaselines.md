# ListSearchFactoryBaselines

查询基线任务列表。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/factory/aiops/{{instance_id}}/baseline`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    工作空间ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
  --X-Project-Id
    optional    string    header    项目ID，获取方法请参见[项目ID和账号ID](projectid_accountid.xml)。
    
    多project场景采用AK/SK认证的接口请求，则该字段必选。
  --instance_id
    required    string    path    DataArts Studio实例ID。
  --workspace_id
    required    string    query    工作空间ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
  --enable
    optional    boolean    query    开启基线任务。
    true: 开启基线任务，系统将会监控基线任务以及其依赖链上游的所有任务。
    false: 关闭基线任务，系统不会监控基线任务以及其依赖链上游的所有任务。
    默认查询全部。
  --limit
    optional    integer    query    分页返回结果，指定每页最大记录数。范围[1,100]
    默认值：10
  --name
    optional    string    query    基线任务名称。
  --offset
    optional    integer    query    分页列表的页数，默认值为1。取值范围大于等于1。
  --order_by
    optional    string    query    排序规则，取值如下：
    - priority asc: 按照优先级升序。
    - priority desc: 按照优先级降序。
    默认不排序。
  --owner_name
    optional    string    query    责任人名称。
  --priority
    optional    integer    query    优先级，取值有1/2/3/4/5，默认查询所有优先级。当同时查询优先级为1/2/3时，样例如下：priority=1&priority=2&priority=3。
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ListSearchFactoryBaselines --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ListSearchFactoryBaselines --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "enable": true,
    "limit": 1,
    "name": "value",
    "offset": 1,
    "order_by": "value",
    "owner_name": "value",
    "priority": 1,
    "workspace_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio ListSearchFactoryBaselines --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  baselines.[N].id
    string    基线任务ID。
  baselines.[N].name
    string    基线任务名称。
  baselines.[N].version
    integer    版本号。
  baselines.[N].create_time
    integer    创建时间戳，单位毫秒。
  baselines.[N].last_update_time
    integer    最后更新时间戳，单位毫秒。
  baselines.[N].type
    string    基线任务类型。
  baselines.[N].owner_id
    string    责任人用户ID。
  baselines.[N].owner_name
    string    责任人用户名称。
  baselines.[N].domain_id
    string    责任人租户ID。
  baselines.[N].domain_name
    string    责任人租户名称。
  baselines.[N].project_id
    string    项目ID。
  baselines.[N].instance_id
    string    DataArts Studio实例ID。
  baselines.[N].workspace_id
    string    工作空间ID。
  baselines.[N].sla_task_ids.[N]
    array<string>    保障作业ID列表。
  baselines.[N].priority
    integer    优先级。
  baselines.[N].sla_min
    integer    天基线承诺分钟。
  baselines.[N].buffer
    integer    预警余量。
  baselines.[N].sla_hour
    integer    天基线承诺小时。
  baselines.[N].exp_min
    integer    天基线预警分钟。
  baselines.[N].exp_hour
    integer    天基线预警小时。
  baselines.[N].hour_exp_detail
    string    小时基线的预警时间配置（JSON格式），key为周期号，value为hh:mm格式。hh的取值范围为[0,47]，mm的取值范围为[0,59]。
  baselines.[N].hour_sla_detail
    string    小时基线的承诺时间配置（JSON格式），key为周期号，value为hh:mm格式。hh的取值范围为[0,47]，mm的取值范围为[0,59]。
  baselines.[N].enable
    boolean    是否生效。
  baselines.[N].alarm_enable
    boolean    报警是否打开。
  baselines.[N].baseline_alarm_enable
    boolean    基线报警是否打开。
  baselines.[N].smn_topics.[N].name
    string    名称。
  baselines.[N].smn_topics.[N].urn
    string    smn urn。
  baselines.[N].smn_topics.[N].notify_method
    string    告警方式：主题、责任人，值班表和钉钉机器人。
  baselines.[N].smn_topics.[N].protocol
    string    告警协议：短信、邮件、电话，示例：["email"]  "email"：邮件传输协议,"sms"：短信传输协议,"callnotify":语音, "dingding":个人钉钉。
  baselines.[N].smn_topics.[N].other_persons
    string    抄送人，示例：["lin","hua"]。
  baselines.[N].smn_topics.[N].max_send_times
    integer    最大告警次数。
  baselines.[N].smn_topics.[N].send_interval
    integer    告警间隔。
  baselines.[N].smn_topics.[N].duty_schedule_id
    integer    值班表id。
  baselines.[N].smn_topics.[N].duty_schedule_name
    string    值班表名称。
  baselines.[N].smn_topics.[N].smn_config_id
    string    机器人id。
  baselines.[N].smn_topics.[N].smn_config_name
    string    机器人名称。
  baselines.[N].event_alarm.[N]
    array<string>    事件告警开启类型。
  baselines.[N].event_smn_topics.[N].name
    string    名称。
  baselines.[N].event_smn_topics.[N].urn
    string    smn urn。
  baselines.[N].event_smn_topics.[N].notify_method
    string    告警方式：主题、责任人，值班表和钉钉机器人。
  baselines.[N].event_smn_topics.[N].protocol
    string    告警协议：短信、邮件、电话，示例：["email"]  "email"：邮件传输协议,"sms"：短信传输协议,"callnotify":语音, "dingding":个人钉钉。
  baselines.[N].event_smn_topics.[N].other_persons
    string    抄送人，示例：["lin","hua"]。
  baselines.[N].event_smn_topics.[N].max_send_times
    integer    最大告警次数。
  baselines.[N].event_smn_topics.[N].send_interval
    integer    告警间隔。
  baselines.[N].event_smn_topics.[N].duty_schedule_id
    integer    值班表id。
  baselines.[N].event_smn_topics.[N].duty_schedule_name
    string    值班表名称。
  baselines.[N].event_smn_topics.[N].smn_config_id
    string    机器人id。
  baselines.[N].event_smn_topics.[N].smn_config_name
    string    机器人名称。
  baselines.[N].sign_enable
    boolean    基线签署是否打开。
  baselines.[N].period.[N].period_num
    integer    周期序号。
  baselines.[N].period.[N].period_time
    string    相应周期的时间。
  total
    integer    总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "baselines": [
    {
      "alarm_enable": true,
      "baseline_alarm_enable": true,
      "buffer": 3600000,
      "create_time": 1770185528978,
      "domain_id": "61c2cde19d9c47cfb2123d4c8ec0d1e8",
      "domain_name": "ei_dlf_l00341563",
      "enable": true,
      "event_alarm": [],
      "event_smn_topics": [],
      "exp_hour": null,
      "exp_min": null,
      "hour_exp_detail": null,
      "hour_sla_detail": null,
      "id": "1317695290897940652",
      "instance_id": "undefined",
      "last_update_time": 1770185528978,
      "name": "11134dddd2",
      "owner_id": "7b71e498e75d44048c9a22dd3c54f978",
      "owner_name": "ei_dlf_l00341563",
      "period": [
        {
          "period_num": 1,
          "period_time": "00:59"
        }
      ],
      "priority": 3,
      "project_id": "62099355b894428e8916573ae635f1f9",
      "sign_enable": false,
      "sla_hour": 0,
      "sla_min": 59,
      "sla_task_ids": [
        "935334"
      ],
      "smn_topics": [
        {
          "duty_schedule_id": 2,
          "duty_schedule_name": "444",
          "max_send_times": 5,
          "name": null,
          "notify_method": "DUTY_SCHEDULE",
          "other_persons": null,
          "protocol": "[\"sms\",\"email\",\"callnotify\"]",
          "send_interval": 5,
          "smn_config_id": null,
          "smn_config_name": null,
          "urn": null
        }
      ],
      "type": "HOUR",
      "version": 1,
      "workspace_id": "62fbba734e634c5087656fc3ff7adf34"
    }
  ],
  "total": 40
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLF.21203",
  "error_msg": "The value of parameter [workspace_id] does not exist, please check again its value."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
