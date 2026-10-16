# ShowRuleRestriction

查询对应管控规则。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/app-center/app-rules/actions/get-rule-restriction`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud Workspace ShowRuleRestriction --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  app_restrict_rule_switch
    boolean    应用管控开关，false：关闭，true：打开
  app_control_mode
    integer    应用管控方式，0：禁止列表应用程序运行
  app_periodic_switch
    boolean    周期性监控开关，false：关闭，true：打开
  app_periodic_interval
    integer    周期性监控间隔时间，单位分钟
  app_force_kill_proc_switch
    boolean    强制kill应用开关，false：关闭，true：打开
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "app_control_mode": 0,
  "app_force_kill_proc_switch": true,
  "app_periodic_interval": 5,
  "app_periodic_switch": false,
  "app_restrict_rule_switch": false
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
