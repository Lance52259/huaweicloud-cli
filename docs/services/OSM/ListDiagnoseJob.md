# ListDiagnoseJob

查询诊断任务执行结果

- 云服务：OSM（OSM）
- 接口版本：v2
- 请求方式：`GET /v2.0/servicerequest/diagnose/job`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --job_id
    optional    string    query    任务id
```

## 请求示例

```bash
hcloud OSM ListDiagnoseJob --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    integer    任务执行的状态 0：准备中，2：执行中，3：完成，4：失败，7：未执行，8：不可用；用于判断任务的是否执行结束，3就是结束了，4,7,8说明是TSC诊断脚本有问题，OSM这边无法处理
  error_code
    string    错误码
  error_msg
    string    错误描述
  job_id
    integer    任务ID
  domain_id
    string    租户ID
  items_result.[N].status
    integer    执行状态
  items_result.[N].visible
    integer    是否可见
  items_result.[N].resource_id
    string    检查项的大类Id
  items_result.[N].resource_name
    string    检查项的大类名称
  items_result.[N].check_id
    string    检查项ID
  items_result.[N].check_name
    string    执行状态
  items_result.[N].problem_level
    integer    问题等级 0:未执行，3 正常，4 异常；可用于判断检查项执行结果
  create_time
    integer    任务创建时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": 0,
  "domain_id": "string",
  "error_code": "string",
  "error_msg": "string",
  "items_result": [
    {
      "check_id": "string",
      "check_name": "string",
      "problem_level": 0,
      "resource_id": "string",
      "resource_name": "string",
      "status": 0,
      "visible": 0
    }
  ],
  "job_id": 0,
  "status": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
