# UpdateInstanceConfigurations

修改指定实例的参数。

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`PUT /v3.1/{{project_id}}/instances/{{instance_id}}/configurations`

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
  --values.{*}
    required    string    body    **参数解释：**
    参数值对象，用户基于默认参数模板自定义的参数值。
    **约束限制:**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    为空时不修改参数值。
```

## 请求示例

```bash
hcloud GaussDBforNoSQL UpdateInstanceConfigurations --cli-profile=profileName --project_id=value --instance_id=value --values.{*}=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  job_id
    string    修改实例参数的异步任务ID。
  restart_required
    boolean    **参数解释：**
    实例是否需要重启。
    **取值范围：**
    - “true”需要重启。
    - “false”不需要重启。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "job_id": "463b4b58-d0e8-4e2b-9560-5dea4552fde9",
  "restart_required": false
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
