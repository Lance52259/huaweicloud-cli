# DeleteAppSwitchJopNote

删除应用级切换记录记录

- 云服务：MAS（MAS）
- 接口版本：v1
- 请求方式：`DELETE /v1/{{project_id}}/instances/{{instance_id}}/applications/{{application_id}}/switch/{{job_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --application_id
    required    string    path    -
  --instance_id
    required    string    path    -
  --job_id
    required    string    path    -
```

## 请求示例

```bash
hcloud MAS DeleteAppSwitchJopNote --cli-profile=profileName --project_id=value --application_id=value --instance_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
