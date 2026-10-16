# UpdateHealthCheck

更新健康检查。

- 云服务：GA（GA）
- 接口版本：v1
- 请求方式：`PUT /v1/health-checks/{{health_check_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --health_check_id
    required    string    path    健康检查ID。
  --health_check.enabled
    optional    boolean    body    是否开启健康检查。
  --health_check.interval
    optional    integer    body    健康检查的时间间隔，单位为秒。
  --health_check.max_retries
    optional    integer    body    最大重试次数。将终端节点的状态从“健康”设置为“不健康”或从“不健康”设置为“健康”所需的连续健康检查次数。
  --health_check.port
    optional    integer    body    健康检查的端口。
  --health_check.protocol
    optional    string    body    监听的网络传输协议类型。
    取值范围：TCP、UDP
  --health_check.timeout
    optional    integer    body    健康检查的超时时间，单位为秒。建议该值小于interval的值。
```

## 请求示例

1. 执行 `hcloud GA UpdateHealthCheck --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GA UpdateHealthCheck --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "health_check": {
      "enabled": true,
      "interval": 1,
      "max_retries": 1,
      "port": 1,
      "protocol": "value",
      "timeout": 1
    }
  },
  "path": {
    "health_check_id": "value"
  }
}
```

```bash
hcloud GA UpdateHealthCheck --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "health_check": {
    "created_at": "2019-01-08T01:21:37.151Z",
    "domain_id": "99a3fff0d03c428eac3678da6a7d0f24",
    "enabled": false,
    "endpoint_group_id": "3a9f50bb-f041-4eac-a117-82472d8a0007",
    "frozen_info": {
      "effect": 1,
      "scene": [
        "ARREAR",
        "POLICE"
      ],
      "status": 2
    },
    "id": "c2b210b2-60c4-449d-91e2-9e9ea1dd7442",
    "interval": 20,
    "max_retries": 2,
    "port": 3334,
    "protocol": "TCP",
    "status": "ACTIVE",
    "timeout": 20,
    "updated_at": "2019-01-08T01:21:37.151Z"
  },
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
