# CreateHealthCheck

创建健康检查。

- 云服务：GA（GA）
- 接口版本：v1
- 请求方式：`POST /v1/health-checks`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --health_check.enabled
    required    boolean    body    是否开启健康检查。
  --health_check.endpoint_group_id
    required    string    body    终端节点组ID。
  --health_check.interval
    required    integer    body    健康检查的时间间隔，单位为秒。
  --health_check.max_retries
    required    integer    body    最大重试次数。将终端节点的状态从“健康”设置为“不健康”或从“不健康”设置为“健康”所需的连续健康检查次数。
  --health_check.port
    required    integer    body    健康检查的端口。
  --health_check.protocol
    required    string    body    监听的网络传输协议类型。
    取值范围：TCP、UDP
  --health_check.timeout
    required    integer    body    健康检查的超时时间，单位为秒。建议该值小于interval的值。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GA CreateHealthCheck --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GA CreateHealthCheck --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "health_check": {
      "enabled": true,
      "endpoint_group_id": "36ce7086-a496-4666-9064-5ba0e6840c75",
      "interval": 30,
      "max_retries": 1,
      "port": 3333,
      "protocol": "TCP",
      "timeout": 30
    }
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GA CreateHealthCheck --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  health_check.id
    string    健康检查ID。
  health_check.endpoint_group_id
    string    终端节点组ID。
  health_check.protocol
    string    监听的网络传输协议类型。
    取值范围：TCP、UDP
  health_check.status
    string    配置状态，取值：
    - ACTIVE：运行中
    - PENDING：待定
    - ERROR：错误
    - DELETING：正在删除
  health_check.port
    integer    健康检查的端口。
  health_check.interval
    integer    健康检查的时间间隔，单位为秒。
  health_check.timeout
    integer    健康检查的超时时间，单位为秒。建议该值小于interval的值。
  health_check.max_retries
    integer    最大重试次数。将终端节点的状态从“健康”设置为“不健康”或从“不健康”设置为“健康”所需的连续健康检查次数。
  health_check.created_at
    string    创建时间。
  health_check.updated_at
    string    更新时间。
  health_check.domain_id
    string    租户ID。
  health_check.enabled
    boolean    是否开启健康检查。
  health_check.frozen_info.status
    integer    云服务或资源实例状态，取值：
    - 0：解冻/正常（云服务恢复正常）。
    - 1：冻结（资源和数据会保留，但租户无法再正常使用云服务）。
    - 2：删除/终止（资源和数据将清除）。
  health_check.frozen_info.effect
    integer    在冻结/解冻操作下，取值：
    - 1（默认值）：冻结可释放。
    - 2：冻结不可释放。
    - 3：冻结后不可续费。
  health_check.frozen_info.scene.[N]
    array<string>    更新云服务状态的业务场景，取值：
    - ARREAR（默认值）：欠费场景。为正常的运营业务场景，包括包周期资源到期、按需资源扣费失败。
    - POLICE：公安冻结场景。
    - ILLEGAL：违规冻结场景。
    - VERIFY：客户未实名认证冻结场景。
    - PARTNER：合作伙伴冻结（合作伙伴冻结子客户资源）。
  request_id
    string    请求ID。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "health_check": {
    "created_at": "2019-01-08T01:21:37.151Z",
    "domain_id": "99a3fff0d03c428eac3678da6a7d0f24",
    "enabled": true,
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
    "interval": 30,
    "max_retries": 1,
    "port": 3333,
    "protocol": "TCP",
    "status": "ACTIVE",
    "timeout": 30,
    "updated_at": "2019-01-08T01:21:37.151Z"
  },
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
