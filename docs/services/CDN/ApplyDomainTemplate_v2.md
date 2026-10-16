# ApplyDomainTemplate

应用域名模板。

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`POST /v1.0/cdn/configuration/templates/{{tml_id}}/apply`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --tml_id
    required    string    path    **参数解释：**
    域名模板ID，可以通过查询域名模板列表接口获取
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --resources
    optional    string    body    **参数解释：**
    域名列表，多个域名使用逗号分隔
    **约束限制：**
    不涉及
    **取值范围：**
    单次最多应用50个域名
    **默认取值：**
    不涉及
```

## 请求示例

```bash
hcloud CDN ApplyDomainTemplate/v2 --cli-profile=profileName --tml_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "detail": [
    {
      "domain_name": "www.example.com",
      "status": "success"
    }
  ],
  "id": "example********************tmli",
  "status": "success"
}
```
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
