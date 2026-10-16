# RestoreRedisPitr

恢复当前Redis实例到指定时间点。

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/redis/instances/{{instance_id}}/pitr`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数解释：**
    实例ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --restore_time
    required    string    body    **参数解释：**
    恢复的指定时间点, 格式为yyyy-mm-ddThh:mm:ssZ字符串格式，T指某个时间的开始，Z指时区偏移量。
    获取方法请参见 查询Redis可恢复时间点 中响应“restore_time”字段下参数的值。
    **取值范围：**
    不涉及。
```

## 请求示例

```bash
hcloud GaussDBforNoSQL RestoreRedisPitr --cli-profile=profileName --project_id=value --instance_id=value --restore_time=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  job_id
    string    **参数解释：**
    任务ID。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "job_id": "20f793fd-2703-4339-bfb5-f1c9065b15c8"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
