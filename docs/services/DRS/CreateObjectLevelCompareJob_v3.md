# CreateObjectLevelCompareJob

创建对象级对比任务。

- 云服务：DRS（DRS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/jobs/{{job_id}}/object/compare`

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
    required    string    path    任务ID。
  --compare_task_num
    optional    integer    body    对比任务线程数量，当前仅cloudDataGuard-cassandra和cloudDataGuard-gausscassandra-to-gausscassandra链路支持。
```

## 请求示例

```bash
hcloud DRS CreateObjectLevelCompareJob/v3 --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  
    object    空响应体。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DRS.10000024",
  "error_msg": "Another operation is being performed on the migration task or the migration task is abnormal."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
