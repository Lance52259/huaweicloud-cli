# CreateToken

获取token信息

- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/logaccessservice/v1/action/token`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Auth-Password
    required    string    header    上述用户对应的密码，vdc_admin密码可以通过账号一览表查询
  --X-Auth-Username
    required    string    header    获取token的账号名,内置用户必须为vdc_admin
  --DsmId
    optional    string    body    只有对接中国移动服务时的DSM标识，调用《中国移动NFV分布式块存储管理接口规范》指标订阅接口时的返回值
```

## 请求示例

```bash
hcloud ManageOneOCHCS CreateToken --cli-profile=profileName --X-Auth-Password=value --X-Auth-Username=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "CallBackUris": [
    {
      "CallBackUri": "https://{endpoint}/dsmLog",
      "UriType": "dsmLog"
    }
  ],
  "ExpiresAt": "2016-05-30T01:00:00.000Z",
  "IssuedAt": "2016-05-30T00:00:00.000Z",
  "Token": "*******************************"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
