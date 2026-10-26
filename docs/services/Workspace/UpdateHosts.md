# UpdateHosts

通过云办公主机的id更新云办公主机的信息，提供给console、赞齐使用。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/hosts`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --hosts.[N].auto_placement
    optional    string    body    自动放置，off-取消自动放置，on-打开自动放置。
  --hosts.[N].host_id
    optional    string    body    云办公主机id。
  --hosts.[N].name
    optional    string    body    云办公主机名称。
```

## 请求示例

```bash
hcloud Workspace UpdateHosts --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
