# ListClusterSecurityConfigurations

查询集群安全参数配置。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/clusters/{{cluster_id}}/security-configurations/{{configuration_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    **参数解释**：
    集群ID。获取方法请参见[获取集群ID](dws_02_00068.xml)。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --configuration_id
    required    string    path    **参数解释**：
    参数组ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --limit
    optional    integer    query    **参数解释**：
    分页查询，每页大小。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    100
  --offset
    optional    integer    query    **参数解释**：
    分页偏移量，从0开始，页数减1。
    **约束限制**：
    不涉及。
    **取值范围**：
    大于等于0
    **默认取值**：
    0
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DWS ListClusterSecurityConfigurations --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWS ListClusterSecurityConfigurations --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "cluster_id": "value",
    "configuration_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DWS ListClusterSecurityConfigurations --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  configurations.[N].name
    string    **参数解释**：
    参数名。
    **取值范围**：
    audit_dml_state：审计dml操作开关；
    audit_system_object：审计DDL操作、其它操作；
    audit_adm：安全管理员用户名；
    audit_exec_status：审计执行结果；
    audit_operation_checked：审计DML操作、审计其它操作的具体勾选项；
    enableSeparationOfDuty：三权分立开关；
    audit_user_violation：越权访问操作；
    ssl：ssl开关；
    require_ssl：是否校验ssl；
    audit_function_exec：审计存储过程执行操作；
    audit_copy_exec：对COPY操作进行记录；
    audit_resource_policy：日志保留策略；
    audit_file_remain_time：时间策略下的最少保留天数，已废弃；
    audit_dml_state_select：审计SELECT操作；
    security_adm：安全管理员；
    audit_dump_switch：日志转储开关；
    kernel_audit_dump_switch：内核日志转储开关；
    audit_system_object_detail：审计DDL操作、其它操作的具体勾选项；
  configurations.[N].value
    string    **参数解释**：
    参数值。
    **取值范围**：
    不涉及。
  count
    integer    **参数解释**：
    总条数。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "configurations": [
    {
      "name": "audit_dump_switch",
      "value": "0"
    },
    {
      "name": "kernel_audit_dump_switch",
      "value": "0"
    },
    {
      "name": "audit_system_object_detail",
      "value": "NODE,SEQUENCE,TEXT SEARCH,TYPE,NODE GROUP,DATA SOURCE,SERVER FOR HADOOP,WORKLOAD,TRIGGER,VIEW,TABLE,USER,SCHEMA,DATABASE"
    }
  ],
  "count": 18
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
