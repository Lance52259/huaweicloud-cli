# SetAiAppSetting

更新AI应用的全局设置

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/aiguard/aiapps/setting`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --api_sign.status
    optional    integer    body    API签名状态（0：禁用，1：启用）
```

## 请求示例

```bash
hcloud WAF SetAiAppSetting --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  api_sign.status
    integer    API签名状态（0：禁用，1：启用）
  api_sign.source_id
    string    访问密钥ID
  api_sign.source_secret
    string    秘密访问密钥
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "api_sign": {
    "source_id": "string",
    "source_secret": "string",
    "status": 0
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
