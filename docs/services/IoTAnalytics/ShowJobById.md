# ShowJobById

获取指定作业的详情

- 云服务：IoTAnalytics（IoTAnalytics）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/streaming/jobs/{{job_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --job_id
    required    string    path    作业ID
```

## 请求示例

```bash
hcloud IoTAnalytics ShowJobById --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_config.{*}
    object    实时分析作业详细配置，每个作业可选择不同的算子进行组合，各算子的使用方法详见：实时分析算子配置指南。
  job_info.job_id
    string    作业ID
  job_info.job_name
    string    作业名称
  job_info.job_input_type
    string    接收数据类型
  job_info.job_description
    string    作业描述
  job_info.job_state
    string    作业状态
  job_info.status
    string    操作状态
  job_info.rtu
    integer    运行作业的RTU个数
  job_info.created_time
    string    创建时间
  job_info.modified_time
    string    修改时间
  job_info.user_id
    string    用户ID
  job_info.has_savepoint
    boolean    已停止作业是否有历史缓存数据
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_config": {
    "definitions": {},
    "operatorInstances": {},
    "relations": {}
  },
  "job_info": {
    "created_time": "string",
    "has_savepoint": true,
    "job_description": "string",
    "job_id": "string",
    "job_input_type": "string",
    "job_name": "string",
    "job_state": "string",
    "modified_time": "string",
    "rtu": 0,
    "status": "string",
    "user_id": "string"
  }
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
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
