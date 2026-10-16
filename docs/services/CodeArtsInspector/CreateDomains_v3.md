# CreateDomains

创建租户的网站资产

- 云服务：CodeArtsInspector（CodeArtsInspector）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/webscan/domains`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --alias
    required    string    body    网站域名的别名
  --domain_name
    required    string    body    网站域名
```

## 请求示例

```bash
hcloud CodeArtsInspector CreateDomains/v3 --cli-profile=profileName --project_id=value --alias=value --domain_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  info_code
    string    状态码:
      * success - 成功
      * failure - 失败
  info_description
    string    返回的提示信息
  domain_id
    string    网站域名ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "domain_id": "2ec0993b8572455aacf14b6f9288b167",
  "info_code": "success",
  "info_description": "Operation succeeded"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
