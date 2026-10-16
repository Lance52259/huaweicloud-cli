# ShowImageQuota

该接口为扩展接口，主要用于查询租户在当前Region的私有镜像的配额数量。

- 云服务：IMS（IMS）
- 接口版本：v2
- 请求方式：`GET /v1/cloudimages/quota`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud IMS ShowImageQuota --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  quotas.resources.[N].type
    string    查询的资源类型。
  quotas.resources.[N].used
    integer    已使用的资源配额。
  quotas.resources.[N].quota
    integer    查询出的资源的总配额。
  quotas.resources.[N].min
    integer    资源的最小配额。
  quotas.resources.[N].max
    integer    资源的最大配额。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "quotas": {
    "resources": [
      {
        "max": 1000,
        "min": 1,
        "quota": 20,
        "type": "image",
        "used": 0
      }
    ]
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
