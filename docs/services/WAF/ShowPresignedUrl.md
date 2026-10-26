# ShowPresignedUrl

获取预签名URL用于自定义大模型测试

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/aiguard/{{operation_name}}/presigned-url`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --operation_name
    required    string    path    **参数解释：**
    操作名称
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 请求示例

```bash
hcloud WAF ShowPresignedUrl --cli-profile=profileName --project_id=value --operation_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  presigned_url
    string    预签名URL
  expire
    integer    过期时间（秒）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "expire": 0,
  "presigned_url": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
