# ListJob

获取CFW任务执行状态

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/jobs/{{job_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --job_id
    required    string    path    **参数解释**：
    创建按需防火墙返回的任务ID，可通过调用[创建防火墙接口](CreateFirewall.xml)返回值获得。返回值中job_id即为此处的job_id
    **约束限制**：
    不涉及
    **取值范围**：
    32位UUID
    **默认取值**：
    不涉及
```

## 请求示例

```bash
hcloud CFW ListJob --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.id
    string    **参数解释**：
    创建按需防火墙任务ID
    **取值范围**：
    不涉及
  data.status
    string    **参数解释**：
    任务执行状态，用于展示创建防火墙是否成功。
    **取值范围**：
    - Running：表示任务正在执行。
    - Success：表示任务执行成功。
    - Failed：表示任务执行失败。
  data.begin_time
    string    **参数解释**：
    创建时间
    **取值范围**：
    格式为“yyyy-mm-ddThh:mm:ssZ”，其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
    例如：
    - 2023-10-26T10:30:00Z 表示： 2023年10月26日10点30分00秒，UTC时间
    - 2023-10-26T10:30:00+0800 表示： 2023年10月26日10点30分00秒，比UTC时间快8小时，也就是北京时间。
  data.end_time
    string    **参数解释**：
    结束时间
    **取值范围**：
    格式为“yyyy-mm-ddThh:mm:ssZ”，其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
    例如：
    - 2023-10-26T10:30:00Z 表示： 2023年10月26日10点30分00秒，UTC时间
    - 2023-10-26T10:30:00+0800 表示： 2023年10月26日10点30分00秒，比UTC时间快8小时，也就是北京时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "begin_time": 1641370501000,
    "end_time": 1641370515000,
    "id": "f588ce71-e26c-400d-8981-f854355f6849",
    "status": "Success"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
