# ListQuotas

查询租户资源配额。

- 云服务：CloudPond（CloudPond）
- 接口版本：v1
- 请求方式：`GET /v1/{{domain_id}}/quotas`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    path中租户的账号ID
```

## 请求示例

```bash
hcloud CloudPond ListQuotas/v1 --cli-profile=profileName --domain_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  quotas.resources.[N].type
    string    资源类型
    取值范围：
     - edge_site：边缘小站
     - compute_device：计算设备
  quotas.resources.[N].quota
    integer    资源的总配额
    约束：资源的默认配额数可以修改，默认配置：边缘小站（10）
  quotas.resources.[N].used
    integer    已创建的资源个数
    取值范围：0~quota值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "quotas": {
    "resources": [
      {
        "quota": 10,
        "type": "edge_site",
        "used": 7
      }
    ]
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
