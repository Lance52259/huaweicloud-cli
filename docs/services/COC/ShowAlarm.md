# ShowAlarm

查询Alarm。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`GET /v1/alarm-mgmt/alarm/{{alarm_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --alarm_id
    required    string    path    告警id
```

## 请求示例

```bash
hcloud COC ShowAlarm --cli-profile=profileName --alarm_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.id
    string    唯一标识ID
  data.name
    string    名称
  data.importance
    string    严重类型，urgent（紧急）、major（重要）、minor（次要）、warn（提示）
  data.come_from
    string    数据源
  data.come_from_en
    string    数据源英文名
  data.transfer_rule
    string    流转规则id
  data.transfer_rule_name
    string    流转规则名
  data.app
    string    应用
  data.status
    string    状态，告警中alarming，已解决resolved
  data.owner
    string    责任人id
  data.owner_name
    string    责任人姓名
  data.owner_alias
    string    责任人别名
  data.converge_count
    integer    收敛量
  data.associate_event_id
    string    关联事件id
  data.domain_id
    string    租户账号
  data.creator
    string    创建人id
  data.creator_name
    string    创建人姓名
  data.create_time
    integer    创建时间
  data.update_time
    integer    更新时间
  data.remarks
    string    备注
  data.region
    string    区域regionId
  data.task_type
    string    任务类型 ：SCRIPT脚本，RUNBOOK作业
  data.associated_task_type
    string    任务类型分类 CUSTOMIZATION自定义，COMMUNAL公共
  data.associated_task_id
    string    脚本或作业id
  data.associated_task_name
    string    脚本或作业名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
