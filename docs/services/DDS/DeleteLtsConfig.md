# DeleteLtsConfig

将实例日志与LTS日志流解除关联，后台将取消上传实例日志到的LTS日志流里。

- 云服务：DDS（DDS）
- 接口版本：v3
- 请求方式：`DELETE /v3/{{project_id}}/instances/logs/lts-configs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --lts_configs.[N].instance_id
    optional    string    body    实例ID。
  --lts_configs.[N].log_type
    optional    string    body    LTS日志类型，不能为空，具有以下日志类型。
    - audit_log
```

## 请求示例

```bash
hcloud DDS DeleteLtsConfig --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
