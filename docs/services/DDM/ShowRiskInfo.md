# ShowRiskInfo

内核版本风险提醒

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/show-risk-info`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    DDM实例ID。
```

## 请求示例

```bash
hcloud DDM ShowRiskInfo --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  risks.[N].instance_id
    string    实例ID。
  risks.[N].engine_name
    string    引擎名称。
  risks.[N].engine_version
    string    当前引擎版本。
  risks.[N].level
    integer    风险等级。
  risks.[N].suggest
    string    建议升级原因。
  risks.[N].influence
    string    升级影响。
  risks.[N].guidance
    string    指导连接。
  risks.[N].service_impact_duration
    string    业务影响时长。
  risks.[N].upgrade_duration
    string    升级时长。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"risks\": [\n    {\n      \"instance_id\": \"d697f4a676d64e68a323711e559b021din09\",\n      \"engine_name\": \"ddm\",\n      \"engine_version\": \"3.1.3.0\",\n      \"level\": 1,\n      \"suggest\": \"偶发场景下MySQL客户端无法正确结束查询的问题，建议在业务低峰期升级到3.1.0.7稳定版本。\",\n      \"influence\": \"DDM实例升级时采取多节点滚动升级策略，业务侧会感知秒级连接闪断，建议业务低峰期进行升级，并确保您的应用有自动重连机制。\",\n      \"guidance\": \"https://support.huaweicloud.com/usermanual-ddm/ddm_06_0042.html\",\n      \"service_impact_duration: \"正常业务负载下闪断时长\u003c60s。\",\n      \"upgrade_duration\": \"与升级实例节点数相关，单节点升级时长约5min。\"\n    }\n  ]\n}"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.280001",
  "error_msg": "Parameter error."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.280001",
  "error_msg": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
