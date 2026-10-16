# ValidateWeakPassword

校验数据库root用户密码的安全性。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/weak-password-verification`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**:
    语言。
    **约束限制**:
    不涉及。
    **取值范围**:
      - zh-cn
      - en-us
    
    **默认取值**:
    en-us
  --password
    required    string    body    数据库帐号密码。
```

## 请求示例

```bash
hcloud GaussDBforopenGauss ValidateWeakPassword --cli-profile=profileName --project_id=value --password=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_weak_password
    boolean    是否为弱密码。
    - 返回"true"，是弱密码。
    - 返回"false"，不是弱密码。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_weak_password": false
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
