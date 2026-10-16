# ShowAuditUpgradeStatus

查询租户的实例是否可升级

- 云服务：DBSS（DBSS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/audit/upgrade/status`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud DBSS ShowAuditUpgradeStatus --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  audit_upgrade_infos.[N].current_version
    string    当前版本
  audit_upgrade_infos.[N].instance_id
    string    实例ID
  audit_upgrade_infos.[N].status
    integer    状态 
    - 0：正在升级 
    - 1：满足条件未升级 
    - 2：不满足升级条件
  audit_upgrade_infos.[N].steps.[N].msg
    string    消息
  audit_upgrade_infos.[N].steps.[N].result_code
    string    结果码
  audit_upgrade_infos.[N].steps.[N].step_name
    string    步骤名称
  audit_upgrade_infos.[N].steps.[N].time
    string    升级时间
  audit_upgrade_infos.[N].total
    integer    总量
  audit_upgrade_infos.[N].upgrade_version
    string    升级版本
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "audit_upgrade_infos": [
    {
      "current_version": "25.07.21.163957",
      "instance_id": "5ac5856d-5c40-431d-98cc-1501eb7d8e11",
      "status": 2,
      "total": 1
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
