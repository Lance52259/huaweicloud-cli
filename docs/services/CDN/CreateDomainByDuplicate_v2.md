# CreateDomainByDuplicate

将存量加速域名的配置复制给新添加的域名。
- 已开通CDN服务。
- 如果加速域名的服务范围包含中国大陆，加速域名需要已完成备案。
- 单租户调用频率：20次/min。

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`POST /v1.0/cdn/configuration/domains/duplicate`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_name
    required    string    body    **参数解释：**
    需要添加到CDN控制台加速的域名
    > 添加泛域名后，该泛域名所有次级域名均默认接入CDN加速。
    
    **约束限制：**
    加速域名不允许重复添加
    **取值范围：**
    - 域名长度不能超过200个字符
    - 支持大小写字母、数字、"-"、"."，首尾字符不能是"-"或"."
    - 泛域名场景下支持"*"，且"*"必须为首字符
    - 域名单节点长度不超过63个字符，即：xxx.xxx.com中，xxx的字符数不超过63个字符
    
    **默认取值：**
    不涉及
  --reference_domain_name
    required    string    body    **参数解释：**
    存量加速域名，将该域名的配置复制给新添加的域名。
    
    **约束限制：**
    已经在CDN添加成功的域名。
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 请求示例

```bash
hcloud CDN CreateDomainByDuplicate/v2 --cli-profile=profileName --domain_name=value --reference_domain_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error": {
    "error_code": "CDN.0001",
    "error_msg": "Parameter error."
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
