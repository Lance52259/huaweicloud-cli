# ListP2cVpnGatewayJobs

list resource jobs

- 云服务：VPN（VPN）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/p2c-vpn-gateways/jobs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    分页查询时每页返回的记录数量
  --marker
    optional    string    query    上一页最后一条资源记录的创建时间，为空时为查询第一页。使用说明：必须与limit一起使用。
  --resource_id
    optional    string    query    资源ID
```

## 请求示例

```bash
hcloud VPN ListP2cVpnGatewayJobs --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求ID
  jobs.[N].id
    string    任务ID
  jobs.[N].resource_id
    string    资源Id
  jobs.[N].job_type
    string    任务类型
  jobs.[N].status
    string    任务状态
  jobs.[N].created_at
    string    创建时间
  jobs.[N].expected_time_seconds
    integer    预计剩余执行时间，单位：s
  jobs.[N].finished_at
    string    完成时间
  jobs.[N].error_message
    string    错误信息
  jobs.[N].sub_jobs.[N].id
    string    任务ID
  jobs.[N].sub_jobs.[N].job_type
    string    任务类型
  jobs.[N].sub_jobs.[N].status
    string    任务状态
  jobs.[N].sub_jobs.[N].expected_time_seconds
    integer    预计剩余执行时间，单位：s
  jobs.[N].sub_jobs.[N].created_at
    string    创建时间
  jobs.[N].sub_jobs.[N].finished_at
    string    完成时间
  jobs.[N].sub_jobs.[N].error_message
    string    错误信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "jobs": [
    {
      "created_at": "string",
      "error_message": "string",
      "expected_time_seconds": 0,
      "finished_at": "string",
      "id": "string",
      "job_type": "upgrade",
      "resource_id": "string",
      "status": "upgrading",
      "sub_jobs": [
        {
          "created_at": "string",
          "error_message": "string",
          "expected_time_seconds": 0,
          "finished_at": "string",
          "id": "string",
          "job_type": "prepare_resource",
          "status": "init"
        }
      ]
    }
  ],
  "request_id": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
