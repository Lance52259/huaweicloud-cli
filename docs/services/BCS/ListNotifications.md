# ListNotifications

获取全部通知

- 云服务：BCS（BCS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/notifications`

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
hcloud BCS ListNotifications --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  notifications.[N].channel_name
    string    通道名称
  notifications.[N].status
    string    当前状态
  notifications.[N].updated_time
    string    更新时间
  notifications.[N].tc3_need
    boolean    是否开启可信
  notifications.[N].invitor_info.invitor_id
    string    邀请方用户id
  notifications.[N].invitor_info.invitor_name
    string    邀请方用户名
  notifications.[N].invitor_info.invitor_bcs_id
    string    邀请方的服务实例id
  notifications.[N].invitor_info.invitor_bcs_name
    string    邀请方的服务实例名
  notifications.[N].invitor_info.invitor_consensus
    string    邀请方的共识
  notifications.[N].invitor_info.invitor_project_id
    string    邀请方的projectID
  notifications.[N].invitor_info.invitor_cluster_type
    string    邀请方的集群类型
  notifications.[N].invitor_info.invitor_database_type
    string    邀请方数据库类型
  notifications.[N].invitor_info.invitor_signature_algorithm
    string    邀请方的签名算法
  notifications.[N].invitor_info.invitor_fabric_version
    string    邀请方的fabric版本
  notifications.[N].invitor_info.order_fade_enabled
    boolean    是否允许共识节点老化
  notifications.[N].invitor_info.order_fade_cache
    integer    共识节点的老化阈值
  notifications.[N].invitee_info.invitee_id
    string    被邀请用户id
  notifications.[N].invitee_info.invitee_name
    integer    被邀请租户名称
  notifications.[N].invitee_info.invitee_bcs_name
    string    被邀请的服务实例名称
  notifications.[N].invitee_info.invitee_bcs_id
    string    被邀请的服务实例id
  notifications.[N].invitee_info.invitee_project_id
    string    被邀请的项目id
  notifications.[N].hide
    integer    是否删除
  notifications.[N].invitee_orgs.[N].name
    string    组织名称
  notifications.[N].invitee_orgs.[N].name_hash
    string    组织hash
  notifications.[N].invitee_orgs.[N].node_count
    integer    组织节点
  notifications.[N].invitee_orgs.[N].status
    string    状态
  notifications.[N].invitee_orgs.[N].status_detail
    string    状态描述
  notifications.[N].read_status
    integer    阅读状态值
  notifications.[N].cross_version_upgrade
    string    跨版本进行升级
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "BCS.4006014",
  "error_msg": "Invalid Parameter quotasType : ecs"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "BCS.4010401",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "BCS.4030403",
  "error_msg": "No permissions to request this method"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "BCS.4040404",
  "error_msg": "Not Found:the url is not found"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "BCS.5000500",
  "error_msg": "Internal Server Error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
