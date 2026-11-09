# VerifyAgency

校验当前用户是否有权使用指定委托，仅支持委托给ModelArts服务的委托，通过PDP5的iam:agencies:pass鉴权判定

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/atelier/agency/verify`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --agency_name
    required    string    body    **参数解释**：
    授权内容。
    - 当授权类型是委托，该字段为委托名称。
    - 当授权类型是访问密钥，该字段为访问密钥ID（AK）。
    
    **取值范围**：长度限制64个字符。
```

## 请求示例

```bash
hcloud ModelArts VerifyAgency --cli-profile=profileName --project_id=value --agency_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_authorized
    boolean    是否有权使用该委托，true表示有权，false表示无权
  agency_name
    string    **参数解释**：
    授权内容。
    - 当授权类型是委托，该字段为委托名称。
    - 当授权类型是访问密钥，该字段为访问密钥ID（AK）。
    
    **取值范围**：长度限制64个字符。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "agency_name": "modelarts_agency",
  "is_authorized": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
