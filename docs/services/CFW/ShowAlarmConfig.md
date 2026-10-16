# ShowAlarmConfig

获取告警配置信息

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/cfw/alarm/config`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --fw_instance_id
    required    string    query    防火墙ID，可通过[防火墙ID获取方式](cfw_02_0028.xml)获取
  --enterprise_project_id
    optional    string    query    企业项目ID，用户根据组织规划企业项目，对应的ID为企业项目ID，可通过[如何获取企业项目ID](cfw_02_0027.xml)获取，用户未开启企业项目时为0
```

## 请求示例

```bash
hcloud CFW ShowAlarmConfig --cli-profile=profileName --project_id=value --fw_instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data
    object    -
  alarm_configs.[N].account_name
    string    -
  alarm_configs.[N].alarm_id
    string    -
  alarm_configs.[N].alarm_time_period
    integer    告警周期，0：8时到22时，1：全天
  alarm_configs.[N].alarm_type
    integer    告警类型 0:攻击告警; 1:流量超额预警; 2:EIP未防护告警; 3:威胁情报告警
  alarm_configs.[N].enable_status
    integer    告警状态 0:失效; 1:生效
  alarm_configs.[N].frequency_count
    integer    告警触发频次
  alarm_configs.[N].frequency_time
    integer    告警频次时间范围，以分钟为单位
  alarm_configs.[N].language
    string    告警语言，zh-cn为中文，en-us为英文
  alarm_configs.[N].name
    string    通知群组名称
  alarm_configs.[N].severity
    string    告警等级，当type为0和4时，severity为CRITICAL,HIGH,MEDIUM,LOW四种等级的组合字符串，当type为2时，severity固定为3
  alarm_configs.[N].topic_urn
    string    告警topic的urn
  alarm_configs.[N].username
    string    用户名称，为cfw
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "alarm_configs": [
    {
      "alarm_time_period": 0,
      "alarm_type": 1,
      "enable_status": 0,
      "severity": "1"
    },
    {
      "alarm_time_period": 0,
      "alarm_type": 2,
      "enable_status": 0,
      "severity": "3"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
