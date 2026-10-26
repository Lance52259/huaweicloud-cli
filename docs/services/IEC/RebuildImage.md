# RebuildImage

重试边缘镜像任务。

- 云服务：IEC（IEC）
- 接口版本：v1
- 请求方式：`POST /v1/{{domain_id}}/jobs/{{job_id}}/action`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    租户ID。
  --job_id
    required    string    path    任务ID。
  --action
    required    string    body    重试镜像任务动作，取值retry。
```

## 请求示例

```bash
hcloud IEC RebuildImage --cli-profile=profileName --domain_id=value --job_id=value --action=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
