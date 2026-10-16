# UpdateServerAutoTerminateTime

修改按需服务器，设置定时删除时间。如果设置的定时删除时间为空字符串，表示取消定时删除。

该接口支持企业项目细粒度权限的校验，具体细粒度请参见 ecs:cloudServers:put。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/cloudservers/{{server_id}}/actions/update-auto-terminate-time`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --server_id
    required    string    path    云服务器ID。
  --auto_terminate_time
    required    string    body    定时删除时间
```

## 请求示例

```bash
hcloud ECS UpdateServerAutoTerminateTime --cli-profile=profileName --project_id=value --server_id=value --auto_terminate_time=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
