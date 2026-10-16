# RetryShipperAuthorization

重新授权

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/siem/shippers/{{shipper_id}}/authorization/retry`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --shipper_id
    required    string    path    投递ID
  --workspace_id
    required    string    path    工作空间ID
  --param
    optional    string    query    根据param的传参决定，传类型的一级菜单id，如：(lts_group_id)是一串id
```

## 请求示例

```bash
hcloud SecMaster RetryShipperAuthorization/v1 --cli-profile=profileName --project_id=value --shipper_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    integer    错误码，0表示成功，其他值表示错误
  msg
    string    返回的状态信息，用于描述当前请求的结果
  data.[N]
    array<string>    投递数据
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": 0,
  "data": [
    "lts_group_id111",
    "lts_group_id222"
  ],
  "msg": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
