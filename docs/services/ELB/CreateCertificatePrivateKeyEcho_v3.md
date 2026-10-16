# CreateCertificatePrivateKeyEcho

开启或关闭ELB证书的私钥字段回显开关。该开关用于设置各个ELB证书接口的响应字段private_key和enc_private_key是否展示。若开启则证书的详情、列表、更新和创建接口返回私钥内容；不开启则返回脱敏后内容（******）。该开关影响整个租户项目（project），默认开启。

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/elb/certificates/settings/private-key-echo`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --private_key_echo
    required    boolean    body    **参数解释**：ELB证书的私钥回显开关。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - true：开启回显，证书的列表、详情、创建和更新接口响应字段将会显示私钥内容。
    - false：关闭回显，证书的所有接口响应不显私钥内容，使用脱敏内容（*****）代替。
    
    **默认取值**：不涉及
```

## 请求示例

```bash
hcloud ELB CreateCertificatePrivateKeyEcho/v3 --cli-profile=profileName --project_id=value --private_key_echo=true
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  request_id
    string    **参数解释**：请求ID。
    
    **取值范围**：由数字、小写字母和中划线（-）组成的字符串，自动生成。
  private_key_echo
    boolean    **参数解释**：ELB证书的私钥回显开关。
    
    **取值范围**：
    - true：开启回显，证书的列表、详情、创建和更新接口响应字段将会显示私钥内容。
    - false：关闭回显，证书的所有接口响应不显私钥内容，使用脱敏内容（*****）代替。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "private_key_echo": true,
  "request_id": "98414965-856c-4be3-8a33-3e08432a222e"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
