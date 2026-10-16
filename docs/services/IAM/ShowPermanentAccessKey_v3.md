# ShowPermanentAccessKey

该接口可以用于[管理员](https://support.huaweicloud.com/usermanual-iam/iam_01_0001.html)查询IAM用户的指定永久访问密钥，或IAM用户查询自己的指定永久访问密钥。

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`GET /v3.0/OS-CREDENTIAL/credentials/{{access_key}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --access_key
    required    string    path    待查询的指定AK。
```

## 请求示例

```bash
hcloud IAM ShowPermanentAccessKey/v3 --cli-profile=profileName --access_key=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  credential.user_id
    string    IAM用户ID。
  credential.access
    string    查询的AK。
  credential.status
    string    访问密钥状态。
  credential.create_time
    string    访问密钥创建时间。
  credential.last_use_time
    string    访问密钥的上次使用时间。
  credential.description
    string    访问密钥描述信息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "credential": {
    "access": "LOSZM4YRVLKOY9E8XYE1",
    "create_time": "2020-01-08T06:26:08.123059Z",
    "description": "",
    "last_use_time": "2020-01-08T06:26:08.123059Z",
    "status": "active",
    "user_id": "07609fb9358010e21f7bc003751c7c32"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
