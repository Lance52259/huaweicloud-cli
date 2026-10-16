# UpdateAccessProgress

返回接入进度

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/waf/instance/{{instance_id}}/access-progress`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数解释：**
    域名Id
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --status
    required    integer    body    **参数解释：**
    完成情况
    **约束限制：**
    不涉及
    **取值范围：**
    - 0:未完成
    - 1:完成
    - 2:跳过
    **默认取值：**
    不涉及
  --step
    required    integer    body    **参数解释：**
    接入步骤
    **约束限制：**
    不涉及
    **取值范围：**
    - 1 : 回源IP加白步骤
    - 2 : 本地验证步骤
    - 3 : 修改DNS解析步骤
    **默认取值：**
    不涉及
```

## 请求示例

```bash
hcloud WAF UpdateAccessProgress --cli-profile=profileName --project_id=value --instance_id=value --status=1 --step=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  step
    integer    **参数解释：**
    接入步骤
    **约束限制：**
    不涉及
    **取值范围：**
    - 1 : 回源IP加白步骤
    - 2 : 本地验证步骤
    - 3 : 修改DNS解析步骤
    **默认取值：**
    不涉及
  status
    integer    **参数解释：**
    完成情况
    **约束限制：**
    不涉及
    **取值范围：**
    - 0:未完成
    - 1:完成
    - 2:跳过
    **默认取值：**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "status": 0,
  "step": "1,"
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
