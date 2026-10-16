# SetRecyclePolicy

设置实例回收站策略

- 云服务：DDS（DDS）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/instances/recycle-policy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --recycle_policy.enabled
    required    boolean    body    **参数解释：**
    打开回收策略。
    **约束限制：**
    不可关闭。
    **取值范围：**
    true。
    **默认取值：**
    true。
  --recycle_policy.retention_period_in_days
    optional    integer    body    **参数解释：**
    策略保持时长（1-7天），天数为正整数，不填默认保留7天。
    **约束限制：**
    正整数。
    **取值范围：**
    1-7。
    **默认取值：**
    7。
```

## 请求示例

```bash
hcloud DDS SetRecyclePolicy --cli-profile=profileName --project_id=value --recycle_policy.enabled=true
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
