# UpdateIngressEipV2

更新实例入公网带宽，仅当实例为ELB类型时支持

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/apigw/instances/{{instance_id}}/ingress-eip`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID，在API网关控制台的“实例信息”中获取。
  --bandwidth_charging_mode
    optional    string    body    入公网带宽计费类型：
    - bandwidth：按带宽计费
    - [traffic：按流量计费](tag:hws_test)
  --bandwidth_size
    optional    integer    body    入公网带宽
    
    单位：Mbit/s
```

## 请求示例

```bash
hcloud APIG UpdateIngressEipV2/v2 --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  instance_id
    string    实例ID
  message
    string    公网入口变更的任务信息
  job_id
    string    任务编号
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "instance_id": "6a7d71827fd54572b1f31aa9548fcc81",
  "job_id": "JOB-a7c1241c33334490a3fdcd11102bcbda",
  "message": "JOB_ASSIGNED_FOR_UPDATE_0077I:The job JOB-a7c1241c33334490a3fdcd11102bcbda is assigned to the instance 6a7d71827fd54572b1f31aa9548fcc81 for running updating"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIC.9211",
  "error_msg": "update bandwidth size failed"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "APIC.7102",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "APIC.7106",
  "error_msg": "No permissions to request for the method"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "APIC.7302",
  "error_msg": "Instance not found"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "APIC.9000",
  "error_msg": "Failed to request internal service"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
