# ListAuditInstanceJobsNew

查询实例创建任务信息

- 云服务：DBSS（DBSS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/audit/{{resource_id}}/jobs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --resource_id
    required    string    path    资源ID。可在查询实例列表接口的resource_id获取。
```

## 请求示例

```bash
hcloud DBSS ListAuditInstanceJobsNew --cli-profile=profileName --project_id=value --resource_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  jobs.[N].job_id
    string    任务ID。
  jobs.[N].status
    string    任务状态
    - SUCCESS：成功
    - RUNNING：运行中
    - FAIL：失败
    - INIT：初始化
    - READY：就绪
  jobs.[N].job_type
    string    类型[废弃，未使用]
  jobs.[N].server_id
    string    虚拟机ID
  jobs.[N].server_name
    string    虚拟机名称
  jobs.[N].resource_id
    string    资源ID
  jobs.[N].begin_time
    integer    开始时间
  jobs.[N].end_time
    integer    结束时间
  jobs.[N].charge_mode
    string    计费模式
    - Period：包周期计费
    - Demand：按需计费
  jobs.[N].error_code
    string    错误码
  jobs.[N].fail_reason
    string    失败原因
  jobs.[N].ha_id
    string    防护实例ID,该字段已废弃
  jobs.[N].ha_name
    string    防护实例名称，该字段已废弃
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "jobs": [
    {
      "begin_time": 1671519371000,
      "charge_mode": "Demand",
      "end_time": 1671519417000,
      "error_code": null,
      "fail_reason": null,
      "ha_id": null,
      "ha_name": null,
      "job_id": "8abf9647852a1daa01852e517e1a1a0b",
      "job_type": null,
      "resource_id": "2c154fdd-0d43-47b7-9cf1-5236bf6a2ca7",
      "server_id": "0aa8f621-bc19-4822-b66d-7ab9ae3c8693",
      "server_name": "DBSS-qct-1220",
      "status": "SUCCESS"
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
