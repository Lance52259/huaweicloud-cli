# ShowRealNameAuthStatus

功能描述：客户在agent使用时查询自己的实名认证状态和类型

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`GET /v2/customers/real-name-auth-status`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud BSS ShowRealNameAuthStatus --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  verified_status
    integer    实名认证状态。enum:-1,0,1,2。 -1未实名认证、0实名认证审核中、1实名认证不通过、2已实名认证
  verified_type
    integer    实名认证类型。实名认证状态为-1未实名认证返回null。enum:0,1。 0个人实名认证、1企业实名认证
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "verified_status": 2,
  "verified_type": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
