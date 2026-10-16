# ShowRedisPitrPolicy

查询Redis恢复到指定时间点策略。

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/redis/instances/{{instance_id}}/pitr/policy`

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
```

## 请求示例

```bash
hcloud GaussDBforNoSQL ShowRedisPitrPolicy --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  enabled
    boolean    **参数解释：**
    标识Redis实例是否开启指定时间点恢复。
    **取值范围：**
     - “true”，表示实例开启Redis指定时间点恢复功能。
     - “false”，表示实例不启用Redis指定时间点恢复功能。
  interval
    integer    **参数解释：**
    数据备份的时间间隔，该数据备份控制redis实例可恢复时间点的间隔，仅在开启时返回。
    **取值范围：**
    不涉及。
  keep_days
    integer    **参数解释：**
    指定已生成的备份文件可以保存的天数，仅在开启时返回。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "enabled": true,
  "interval": 20,
  "keep_days": 7
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
