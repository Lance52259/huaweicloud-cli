# ShowRecyclePolicy

查询实例回收站策略

- 云服务：DDS（DDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/recycle-policy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
```

## 请求示例

```bash
hcloud DDS ShowRecyclePolicy --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  recycle_policy.enabled
    boolean    **参数解释：**
    打开回收策略。
    **约束限制：**
    不可关闭。
    **取值范围：**
    true。
    **默认取值：**
    true。
  recycle_policy.retention_period_in_days
    integer    **参数解释：**
    策略保持时长（1-7天），天数为正整数，不填默认保留7天。
    **约束限制：**
    正整数。
    **取值范围：**
    1-7。
    **默认取值：**
    7。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "recycle_policy": {
    "enabled": true,
    "retention_period_in_days": 3
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
