# CreateEnvironment

在实际的生产中，API提供者可能有多个环境，如开发环境、测试环境、生产环境等，用户可以自由将API发布到某个环境，供调用者调用。对于不同的环境，API的版本、请求地址甚至于包括请求消息等均有可能不同。如：某个API，v1.0的版本为稳定版本，发布到了生产环境供生产使用，同时，该API正处于迭代中，v1.1的版本是开发人员交付测试人员进行测试的版本，发布在测试环境上，而v1.2的版本目前开发团队正处于开发过程中，可以发布到开发环境进行自测等。
为此，API网关提供多共享版-环境管理功能，使租户能够最大化的模拟实际场景，低成本的接入API网关。

- 云服务：APIG（APIG）
- 接口版本：v1
- 请求方式：`POST /v1.0/apigw/envs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --name
    required    string    body    环境的名称，支持英文，数字，下划线，且只能以英文字母开头，3 ~ 64字符。
  --remark
    optional    string    body    描述信息，字符长度不能大于255
    > 中文字符必须为UTF-8或者unicode编码。
```

## 请求示例

```bash
hcloud APIG CreateEnvironment/v1 --cli-profile=profileName --name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  create_time
    string    创建时间
  name
    string    环境名称
  remark
    string    描述信息
  id
    string    环境id
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "create_time": "2017-12-28T12:50:47.0744311Z",
  "env_id": "cca3616a-f368-4b32-9064-b2a631cb3eeb",
  "name": "DEV",
  "remark": "开发环境"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
