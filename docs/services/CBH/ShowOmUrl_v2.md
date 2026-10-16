# ShowOmUrl

获取运维链接

- 云服务：CBH（CBH）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/cbs/instance/get-om-url`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --host_account_name
    required    string    query    被纳管主机的账户
  --ip_address
    required    string    query    被纳管主机IP
  --server_id
    required    string    query    云堡垒机服务器ID
```

## 请求示例

```bash
hcloud CBH ShowOmUrl/v2 --cli-profile=profileName --project_id=value --host_account_name=value --ip_address=value --server_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  state
    string    链接获取状态
        # SUCCESS(0): 成功；非SUCCESS状态都认为获取失败，需要展示错误代码及description
        # IAM_USER_CONFLICT(1016): IAM用户冲突；
        # HOST_NOT_MANAGE(1): 查询主机未被纳管；
        # HOST_ACCOUNT_NOT_EXIST(553): 主机账户不可用；
        # IAM_USER_NO_PERMISSION(901): IAM用户无运维该主机权限；
        # CUR_VERSION_NOT_SUPPORT_OPERATION(9001):当前服务版本不支持;
        # INS_WHITE_LIST_INITIALIZING(9002):实例白名单正在初始化，请稍后重试;
        # UNKNOWN_ERROR(9003):未知错误;
  description
    string    链接获取异常时说明提示
  login_url
    string    ECS运维登录地址
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "login_url": "xxxxxx",
  "state": "SUCCESS"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "description": "请求参数错误。",
  "error_code": 400
}
```
### 错误响应示例（HTTP 401）

```json
{
  "description": "校验TOKEN失败",
  "error_code": 401
}
```
### 错误响应示例（HTTP 403）

```json
{
  "description": "租户无权限操作",
  "error_code": 403
}
```
### 错误响应示例（HTTP 404）

```json
{
  "description": "没有找到CBH资源",
  "error_code": 404
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
