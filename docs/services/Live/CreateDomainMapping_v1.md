# CreateDomainMapping

将用户已创建的播放域名和推流域名建立域名映射关系

- 云服务：Live（Live）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/domains_mapping`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --pull_domain
    required    string    body    直播播放域名
  --push_domain
    required    string    body    直播播放域名关联的推流域名
```

## 请求示例

```bash
hcloud Live CreateDomainMapping/v1 --cli-profile=profileName --project_id=value --pull_domain=value --push_domain=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  pull_domain
    string    直播播放域名
  push_domain
    string    直播播放域名关联的推流域名
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "pull_domain": "play.example.huawei.com",
  "push_domain": "publish.example.huawei.com"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "LIVE.103011019",
  "error_msg": "Request Illegal"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
