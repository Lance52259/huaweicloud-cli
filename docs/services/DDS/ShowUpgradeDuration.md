# ShowUpgradeDuration

查询数据库补丁升级预估时长

- 云服务：DDS（DDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/db-upgrade-duration`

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
    required    string    path    实例ID，可以调用“查询实例列表和详情”接口获取。如果未申请实例，可以调用“创建实例”接口创建。
```

## 请求示例

```bash
hcloud DDS ShowUpgradeDuration --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  strategies.[N].strategy
    string    升级策略
    - minimized_interrupt_time，表示最短中断时间
    - minimized_upgrade_time，最短升级时长
  strategies.[N].estimated_upgrade_duration
    integer    升级时长，单位为分钟
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "strategies": [
    {
      "estimated_upgrade_duration": 10,
      "strategy": "minimized_interrupt_time"
    },
    {
      "estimated_upgrade_duration": 5,
      "strategy": "minimized_upgrade_time"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
