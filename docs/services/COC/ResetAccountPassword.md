# ResetAccountPassword

主机密码重置。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`POST /v1/account-mgmt/accounts/password/reset`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --instance_type
    required    string    body    实例类型
  --resource_provider
    required    string    body    云服务
  --resource_type
    required    string    body    资源类型
  --resources_id.[N]
    required    array<string>    body    实例id列表
  --vendor
    required    string    body    云服务厂商
  --accounts_password_change_status.[N]
    optional    array<string>    body    需要改密的账号的状态，枚举值
    
    TO_BE_CHANGED：待改密
    FAILED：改密失败
    SUCCESSFUL：改密成功
    PROCESSING：改密中
    
    不传默认修改所有状态的账号
```

## 请求示例

1. 执行 `hcloud COC ResetAccountPassword --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC ResetAccountPassword --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "accounts_password_change_status": [
      {}
    ],
    "instance_type": "value",
    "resource_provider": "value",
    "resource_type": "value",
    "resources_id": [
      {}
    ],
    "vendor": "value"
  }
}
```

```bash
hcloud COC ResetAccountPassword --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  provider_code
    string    服务标识
  error_code
    string    请求响应代码，范围：0000~9999，正常时取值：0
  error_msg
    string    请求响应描述
  data
    string    响应数据
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": "success",
  "error_code": 0,
  "error_msg": "",
  "provider_code": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
