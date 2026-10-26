# ModifyDomainWebSwitch

修改域名WEB基础防护开关/CC防护开关

- 云服务：AAD（AAD）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/aad/external/domains/switch`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cc_switch
    required    integer    body    是否开启CC防护开关。0 - 开启， 1 - 关闭。开启CC开关必须同时开启WEB基础防护开关
  --domain_id
    required    string    body    域名id
  --waf_switch
    required    integer    body    是否开启WEB基础防护开关。0 - 开启， 1 - 关闭
```

## 请求示例

```bash
hcloud AAD ModifyDomainWebSwitch/v1 --cli-profile=profileName --project_id=value --cc_switch=1 --domain_id=value --waf_switch=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
