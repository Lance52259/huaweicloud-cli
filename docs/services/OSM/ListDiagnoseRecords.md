# ListDiagnoseRecords

查询诊断历史记录列表

- 云服务：OSM（OSM）
- 接口版本：v2
- 请求方式：`GET /v2.0/servicerequest/diagnose/records`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --page_no
    optional    integer    query    页码
  --page_size
    optional    integer    query    单页大小
  --type
    optional    integer    query    任务类型，例如 ecs诊断任务 1，rds诊断任务 2
```

## 请求示例

```bash
hcloud OSM ListDiagnoseRecords --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_code
    string    错误码
  error_msg
    string    错误描述
  total_count
    integer    总条数
  records.[N].id
    string    ID
  records.[N].status
    string    状态
  records.[N].params.{*}
    string    不同诊断定独有的属性
  records.[N].domain_id
    string    创建人
  records.[N].create_time
    integer    创建时间戳
  records.[N].job_id
    string    任务ID
  records.[N].abnormal_items.[N]
    array<string>    异常项id列表
  records.[N].red_count
    integer    异常项数量
  records.[N].region
    string    区域
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "records": [
    {
      "abnormal_items": [
        "string"
      ],
      "create_time": 0,
      "domain_id": "string",
      "id": "string",
      "job_id": "string",
      "params": {
        "{*}": "string"
      },
      "red_count": 0,
      "region": "string",
      "status": "string"
    }
  ],
  "total_count": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
