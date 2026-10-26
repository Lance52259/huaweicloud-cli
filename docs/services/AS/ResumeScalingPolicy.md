# ResumeScalingPolicy

立即执行或启用或停止一个指定弹性伸缩策略。当伸缩组、伸缩策略状态处于INSERVICE时，伸缩策略才能被正确执行，否则会执行失败。

- 云服务：AS（AS）
- 接口版本：v1
- 请求方式：`POST 01 /autoscaling-api/v1/{{project_id}}/scaling_policy/{{scaling_policy_id}}/action`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --scaling_policy_id
    required    string    path    伸缩策略ID。
  --action
    required    string    body    执行或启用或停止伸缩策略操作的标识。执行：execute。启用：resume。停止：pause。
```

## 请求示例

```bash
hcloud AS ResumeScalingPolicy --cli-profile=profileName --project_id=value --scaling_policy_id=value --action=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
