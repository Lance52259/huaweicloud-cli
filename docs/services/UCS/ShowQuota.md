# ShowQuota

获取UCS配额信息

- 云服务：UCS（UCS）
- 接口版本：v1
- 请求方式：`GET /v1/maintenance/quota/{{domainid}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domainid
    required    string    path    账号id
```

## 请求示例

```bash
hcloud UCS ShowQuota --cli-profile=profileName --domainid=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  quotas.resources.[N].type
    string    配额类型，取值范围：
    - cluster：集群类型配额
    - clustergroup：容器舰队类型配额
    - rule：规则类型配额
    - federation：联邦类型配额
  quotas.resources.[N].quota
    string    配额的总值
  quotas.resources.[N].used
    string    已使用配额
  quotas.resources.[N].unit
    string    单位
  quotas.resources.[N].min
    string    最小值
  quotas.resources.[N].max
    string    最大值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "quotas": {
    "resources": [
      {
        "max": 100,
        "min": 20,
        "quota": 75,
        "type": "cluster",
        "unit": "",
        "used": 8
      },
      {
        "max": 100,
        "min": 20,
        "quota": 50,
        "type": "clustergroup",
        "unit": "",
        "used": 2
      },
      {
        "max": 100,
        "min": 20,
        "quota": 50,
        "type": "rule",
        "unit": "",
        "used": 1
      },
      {
        "max": 50,
        "min": 1,
        "quota": 10,
        "type": "federation",
        "unit": "",
        "used": 1
      }
    ]
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
