# ShowEnterpriseProjectQuota

查询企业项目的配额信息。

- 云服务：EPS（EPS）
- 接口版本：v1
- 请求方式：`GET /v1.0/enterprise-projects/quotas`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud EPS ShowEnterpriseProjectQuota --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  quotas.resources.[N].quota
    integer    总配额
  quotas.resources.[N].type
    string    qutoa的资源类型
  quotas.resources.[N].used
    integer    配额使用量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "quotas": {
    "resources": [
      {
        "quota": 100,
        "type": "enterprise_project",
        "used": 3
      }
    ]
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
