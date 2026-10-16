# CollectPositionAsync

采集数据库位点信息。

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/jobs/{{job_id}}/collect-db-position`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --job_id
    required    string    path    任务ID
  --reset_position_time
    required    string    body    重置位点时间, 使用UTC时间 示例：2023-09-19 15:00:00，UTC时间是2023-09-19T07:00:00Z
```

## 请求示例

```bash
hcloud DRS CollectPositionAsync/v5 --cli-profile=profileName --project_id=value --job_id=value --reset_position_time=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  id
    string    查询结果id
  status
    string    查询状态
    pending：处理中
    failed：失败
    success：成功
  job_id
    string    任务ID
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "id": "0eacda0b-9422-4535-8b62-537d1833638b",
  "job_id": "c7debc9c-8e09-4a5d-8dd6-cc44f78jb20r",
  "status": "pending"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DRS.10000010",
  "error_msg": "Job does not exist, please check job id."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
