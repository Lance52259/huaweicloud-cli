# ShowRiskInfo

查询指定实例的风险版本信息

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/show-risk-info`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例id
```

## 请求示例

```bash
hcloud RDS ShowRiskInfo --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  risks
    array    风险版本信息
  risks.engine_name
    string    当前引擎
  risks.engine_version
    string    当前引擎小版本
  risks.guidance
    string    指导链接，无风险为空
  risks.influence
    string    升级影响，无风险为空
  risks.instance_id
    string    实例id
  risks.level
    integer    风险等级，默认1
  risks.service_impact_duration
    string    业务影响时长，无风险为空
  risks.suggest
    string    建议升级原因,无风险为空
  risks.upgrade_duration
    string    升级时长，无风险为空
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "risks": [
    {
      "engine_name": "postgresql",
      "engine_version": "1.0.21",
      "guidance": "https://support.huaweicloud.com/usermanual-rds/rds_pg_05_0003.html",
      "influence": "升级会重启实例，服务可能会出现1次30秒内的闪断，请您尽量在业务低峰期执行该操作，并确保您的应用有自动重连机制。",
      "instance_id": "d697f4a676d64e68a323711e559b021din03",
      "level": 1,
      "service_impact_duration": "",
      "suggest": "版本会偶现XX的问题，建议客户业务低峰期升级小版本到最新版本。如对上述风险或者版本信息有疑问，您可登录华为云官网提交工单进行咨询。",
      "upgrade_duration": ""
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例名称已存在。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
