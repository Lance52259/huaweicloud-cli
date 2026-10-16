# ListAttackActionTypes

查询攻击防护类型

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/waf/overviews/attack/action-types`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --from
    required    integer    query    **参数解释：**
    起始时间(毫秒时间戳)，需要和to同时使用
    **约束限制：**
    from <= to
    **取值范围：**
    from ~ to 最大范围30天
    **默认取值：**
    不涉及
  --to
    required    integer    query    **参数解释：**
    结束时间(毫秒时间戳)，需要和from同时使用
    **约束限制：**
    from ~ to 最大范围30天
    **取值范围：**
    不能超过当天的结束时间
    **默认取值：**
    不涉及
  --enterprise_project_id
    optional    string    query    **参数解释：**
    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目ID。若需要查询当前用户所有企业项目绑定的资源信息，请传参all_granted_eps。
    **约束限制：**
    不涉及
    **取值范围：**
     - 0：代表default企业项目
     - all_granted_eps：代表所有企业项目
     - 其它企业项目ID：长度为36个字符
    **默认取值：**
    0
```

## 请求示例

```bash
hcloud WAF ListAttackActionTypes --cli-profile=profileName --project_id=value --from=1 --to=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    AttackActionCountItem的总数量
  items.[N].key
    string    **参数解释：**
    防护动作
    **取值范围：**
    - block: 拦截，表示超过“限速频率”将直接拦截。
    - log：仅记录，表示超过“限速频率”将只记录不拦截。
    - captcha：表示超过“限速频率”后弹出验证码，进行人机验证，完成验证后，请求将不受访问限制。人机验证目前支持英文。
    - dynamic_block：上一个限速周期内，请求频率超过“限速频率”将被拦截，那么在下一个限速周期内，请求频率超过“放行频率”将被拦截。
    - advanced_captcha：高阶人机验证，表示超过“限速频率”后弹出验证码，进行人机验证。
  items.[N].num
    integer    **参数解释：**
    数量
    **取值范围：**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "key": "block",
      "num": 5
    },
    {
      "key": "log",
      "num": 3
    }
  ],
  "total": 2
}
```
### 错误响应示例（HTTP 400）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
