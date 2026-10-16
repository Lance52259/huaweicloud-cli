# UnEnrollUserFromIDP

本地化用户。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -X PATCH "https://ip:port/mo/api/moauth/v1/users/localization?user-name=xxx"
```


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`PATCH /mo/api/moauth/v1/users/localization`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --user-id
    optional    string    query    用户id。
  --user-name
    optional    string    query    用户名。
```

## 请求示例

```bash
hcloud ManageOneOCHCS UnEnrollUserFromIDP --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "code": "NoSuchUser",
  "detail": null,
  "err_msg": null,
  "error_code": null,
  "hostId": "2",
  "message": "目标用户不存在",
  "requestId": null,
  "resource": "adaa"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "code": 403,
  "errMsg": "no permission"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
