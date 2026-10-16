# ShowInstanceMonitorExtend

查询实例秒级监控信息。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/monitor-policy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --instance_id
    required    string    path    实例ID。
```

## 请求示例

```bash
hcloud GaussDB ShowInstanceMonitorExtend --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  monitor_switch
    boolean    实例秒级监控开关。
    
    - true，表示开启。
    - false，表示关闭。
  period
    integer    采集周期，仅在monitor_switch为true时返回。
    
    - 1：采集周期为1s。
    - 5：采集周期为5s。
  allow
    boolean    **参数解释**：
    
    能否开启秒级监控。
    
    **取值范围**：
    - true: 可以开启。
    - false：不能开启，8vcpu以下规格不允许开启秒级监控。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "allow": true,
  "monitor_switch": true,
  "period": "1"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
