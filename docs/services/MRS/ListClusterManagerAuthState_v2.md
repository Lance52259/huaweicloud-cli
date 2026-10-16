# ListClusterManagerAuthState

查询集群界面授权状态

- 云服务：MRS（MRS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/clusters/{{cluster_id}}/manager-auth`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID
```

## 请求示例

```bash
hcloud MRS ListClusterManagerAuthState/v2 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  auth_type
    number    查询指定集群界面授权类型，0为界面普通授权，当前仅开放普通授权
  authorized
    boolean    查询集群是否已开启界面授权
  expiration_time
    string    集群界面授权的过期时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "auth_type": 0,
  "authorized": true,
  "expiration_time": 1765964423193
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
