# KeystoneShowSecurityComplianceByOption

该接口可以用于按条件查询账号密码强度策略，查询结果包括密码强度策略的正则表达式及其描述。

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`GET /v3/domains/{{domain_id}}/config/security_compliance/{{option}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    待查询的账号ID，获取方式请参见：[获取账号、IAM用户、项目、用户组、委托的名称和ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)。
  --option
    required    string    path    查询条件。该字段内容为：password_regex或password_regex_description。
    
    password_regex：密码强度策略的正则表达式；password_regex_description：密码强度策略的描述。
```

## 请求示例

```bash
hcloud IAM KeystoneShowSecurityComplianceByOption/v3 --cli-profile=profileName --domain_id=value --option=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  config.password_regex
    string    密码强度策略的正则表达式。(当option为password_regex时返回)
  config.password_regex_description
    string    密码强度策略的描述。(当option为password_regex_description时返回)
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "config": {
    "password_regex": "^(?![A-Z]*$)(?![a-z]*$)(?![\\d]*$)(?![^\\W]*$)\\S{6,32}$"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
