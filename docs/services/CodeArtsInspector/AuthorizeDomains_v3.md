# AuthorizeDomains

认证租户的网站资产

- 云服务：CodeArtsInspector（CodeArtsInspector）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/webscan/domains/authenticate`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --domain_name
    required    string    body    网站域名
  --auth_mode
    optional    string    body    认证方式:
      * file - 文件认证
      * auto - 一键认证
      * free - 免认证，选择此项默认已阅读并了解下述使用要求
              使用须知：
              1、您的账号已完成实名认证，且非受限账号。
              2、您确认您已获得对扫描对象进行扫描的相关合法权利。
              3、您确认您的扫描行为有合法合理目的，且符合适用的法律法规要求，不得利用本服务从事任何黑灰产等非法活动。
              4、若您违反上述承诺，我们有权立即终止您对本服务的使用，并要求您对我们及相关第三方因此遭受的损失进行赔偿。
```

## 请求示例

```bash
hcloud CodeArtsInspector AuthorizeDomains/v3 --cli-profile=profileName --project_id=value --domain_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  info_code
    string    状态码:
      * success - 成功
      * failure - 失败
  info_description
    string    返回的提示信息
  usage_notice
    string    网站域名认证使用须知
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "info_code": "success",
  "info_description": "Operation succeeded",
  "usage_notice": "使用须知： 1、您的账号已完成实名认证，且非受限账号。 2、您确认您已获得对扫描对象进行扫描的相关合法权利。 3、您确认您的扫描行为有合法合理目的，且符合适用的法律法规要求，不得利用本服务从事任何黑灰产等非法活动。 4、若您违反上述承诺，我们有权立即终止您对本服务的使用，并要求您对我们及相关第三方因此遭受的损失进行赔偿。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
