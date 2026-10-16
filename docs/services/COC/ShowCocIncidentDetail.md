# ShowCocIncidentDetail

ShowCocIncidentDetail 获取事件单详情。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`GET /v1/external/incident/{{incident_num}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --incident_num
    required    string    path    事件单号
```

## 请求示例

```bash
hcloud COC ShowCocIncidentDetail --cli-profile=profileName --incident_num=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  provider_code
    string    服务标识
  error_code
    string    请求响应代码，范围：0000~9999，正常时取值：0
  error_msg
    string    请求响应描述
  data.incident_num
    string    事件单号
  data.region.[N]
    array<string>    区域Code，如果自动拉起WarRoom则为必填，现在只支持1个
  data.enterprise_project.[N]
    array<string>    企业项目ID，现在只支持1个
  data.current_cloud_service.[N]
    array<string>    归属应用ID，现在只支持1个
  data.incident_level
    string    事件级别
    参考：枚举 事件级别incident_level
  data.is_service_interrupt
    boolean    业务是否中断，取值：true/false
  data.start_time
    integer    故障发生时间戳
  data.fault_recovery_time
    integer    故障恢复时间戳
  data.fault_delineation_time
    integer    定界完成时间时间戳
  data.incident_ownership
    string    事件归属
    参考：枚举 事件来源incident_ownership
  data.incident_type
    string    事件类别
    参考：枚举 事件类别incident_type
  data.incident_title
    string    事件标题，最大长度：200
  data.incident_description
    string    事件描述，最大长度：600
  data.incident_source
    string    单据来源
    参考：枚举 事件来源incident_source
  data.incident_assignee.[N]
    array<string>    责任人，排班场景和排班角色不能同时为空，现在只支持1个
  data.assignee_scene
    string    排班场景，责任人和排班角色不能同时为空
  data.assignee_role
    string    排班角色，排班场景和责任人不能同时为空
  data.warroom_id
    string    warroom_id
  data.handle_time
    integer    最后一次提交解决方案时间戳
  data.status
    string    状态KEY
  data.create_time
    integer    创单时间戳
  data.creator
    string    创单人
  data.enum_data_list.[N].filed_key
    string    字段KEY 标识哪个字段
  data.enum_data_list.[N].enum_key
    string    枚举KEY
  data.enum_data_list.[N].name_zh
    string    中文名称
  data.enum_data_list.[N].name_en
    string    英文名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "assignee_role": "5c98daa7eb014a78a14919089678310b",
    "assignee_scene": "5c98daa7eb014a78a14919089678310b",
    "create_time": 1705025720537,
    "creator": "25819b46251b46218bf6ad238ddd860c",
    "current_cloud_service": [
      "647703203b1e250e0085152a"
    ],
    "enterprise_project": [
      "6d3fb629-fb4f-4f82-ba3a-796cd79c7"
    ],
    "enum_data_list": [
      {
        "enum_key": "6476f89204a797573e827e2d",
        "filed_key": "current_cloud_service_id",
        "name_en": "COC-CIM",
        "name_zh": "COC-CIM"
      }
    ],
    "fault_delineation_time": 1705025720537,
    "fault_recovery_time": 1705025720537,
    "handle_time": 1705025720537,
    "incident_assignee": "25819b46251b46218bf6ad238ddd860c",
    "incident_description": "事件描述",
    "incident_level": "level_10",
    "incident_num": "IM202401121015200199403234",
    "incident_ownership": "incident_ownership_100",
    "incident_source": "incident_source_manual",
    "incident_title": "事件标题",
    "incident_type": "inc_type_p_security_issues",
    "is_service_interrupt": true,
    "region": [
      "br-cto-beta"
    ],
    "start_time": 1705025720537,
    "status": "INCIDENT_STATUS_ACKNOWLEDGED",
    "warroom_id": "WR202401131003108420100910"
  },
  "error_code": "string",
  "error_msg": "string",
  "provider_code": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "provider_code": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
