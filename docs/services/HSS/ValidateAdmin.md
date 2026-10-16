# ValidateAdmin

校验当前账号是否是管理员账号（包含组织管理员和委托管理员）。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/setting/account/admin`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --region
    optional    string    header    **参数解释**:
    区域ID，用于查询目的区域内的资产。获取方式请参见[获取区域ID](hss_02_0026.xml)。
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
```

## 请求示例

```bash
hcloud HSS ValidateAdmin --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_admin_account
    boolean    是否是管理员账号
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_admin_account": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
