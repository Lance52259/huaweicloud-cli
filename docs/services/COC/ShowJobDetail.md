# ShowJobDetail

查询任务详情。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`GET /v1/jobs/{{job_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --job_id
    required    string    path    **参数解释：**
    任务id。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    字符串，长度1~64个字符。
```

## 请求示例

```bash
hcloud COC ShowJobDetail --cli-profile=profileName --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.id
    string    **参数解释：**
    任务id。
    **取值范围：**
    不涉及。
  data.status
    string    **参数解释：**
    任务状态。
    **取值范围：**
    - waiting：待启动。
    - running：同步中。
    - success：同步成功。
    - failed：同步失败。
  data.start_time
    string    **参数解释：**
    开始时间。
    **取值范围：**
    不涉及。
  data.end_time
    string    **参数解释：**
    结束时间。
    **取值范围：**
    不涉及。
  data.domain_id
    string    **参数解释：**
    租户id。
    **取值范围：**
    不涉及。
  data.job_name
    string    **参数解释：**
    任务名称。
    **取值范围：**
    不涉及。
  data.cost
    integer    **参数解释：**
    任务耗时总数。
    **取值范围：**
    不涉及。
  data.detail
    string    **参数解释：**
    任务执行结果详情。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "cost": null,
    "detail": null,
    "domain_id": "dc2d76541f754d68a4c8d150262d92c2",
    "end_time": null,
    "id": "47cabdf0-a072-4a8b-b4c4-ddc3b12d145f",
    "job_name": "ManualSyncRmsResourceJob",
    "start_time": 1754294698133,
    "status": "running"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
