# DeleteServerGroup

删除云服务器组。

与原生的删除云服务器组接口不同之处在于该接口支持企业项目细粒度权限的校验。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`DELETE /v1/{{project_id}}/cloudservers/os-server-groups/{{server_group_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --server_group_id
    required    string    path    弹性云服务器组UUID。
```

## 请求示例

```bash
hcloud ECS DeleteServerGroup --cli-profile=profileName --project_id=value --server_group_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
