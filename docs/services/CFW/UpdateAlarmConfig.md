# UpdateAlarmConfig

修改告警配置接口

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/cfw/alarm/config`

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
  --account_name
    optional    string    body    账户名称
  --alarm_id
    optional    string    body    账户名称ID.
  --alarm_time_period
    optional    integer    body    告警周期，0：全天，1：8时到22时，为必传参数
  --alarm_type
    optional    integer    body    告警类型 0：攻击告警; 1：流量超额预警; 2：EIP未防护告警; 3：异常外联告警，为必传参数
  --enable_status
    optional    integer    body    告警状态 0：失效; 1：生效，为必传参数
  --frequency_count
    optional    integer    body    告警触发频次，为必传参数
  --frequency_time
    optional    integer    body    告警频次时间范围，以分钟为单位，为必传参数
  --language
    optional    string    body    告警语言，zh-cn为中文，en-us为英文
  --severity
    optional    string    body    告警等级，当type为0和4时，severity为CRITICAL,HIGH,MEDIUM,LOW四种等级的组合字符串，当type为1时，severity为2；当type为2时，severity固定为3，为必传参数
  --topic_urn
    optional    string    body    告警urn，为必传参数
  --username
    optional    string    body    用户名称，为cfw，为必传参数
```

## 请求示例

1. 执行 `hcloud CFW UpdateAlarmConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW UpdateAlarmConfig --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "account_name": "value",
    "alarm_id": "value",
    "alarm_time_period": 1,
    "alarm_type": 1,
    "enable_status": 1,
    "frequency_count": 1,
    "frequency_time": 1,
    "language": "value",
    "severity": "value",
    "topic_urn": "value",
    "username": "value"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "fw_instance_id": "value"
  }
}
```

```bash
hcloud CFW UpdateAlarmConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.id
    string    数据id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "id": "8de37729-026d-412f-ba82-80c46f388d14"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
