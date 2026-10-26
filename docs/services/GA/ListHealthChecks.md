# ListHealthChecks

查询健康检查列表。

- 云服务：GA（GA）
- 接口版本：v1
- 请求方式：`GET /v1/health-checks`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --endpoint_group_id
    optional    string    query    终端节点组ID。
  --id
    optional    string    query    资源ID。
  --limit
    optional    integer    query    分页查询每页的资源个数。如果不设置，则默认为500。
  --marker
    optional    string    query    分页查询的起始的资源ID，表示上一页最后一条查询资源记录的ID。不指定时表示查询第一页。
    必须与limit一起使用。
  --page_reverse
    optional    boolean    query    分页的顺序，true表示从后往前分页，false表示从前往后分页，默认为false。
  --status
    optional    string    query    配置状态，可选范围:
    - ACTIVE：运行中
    - PENDING：待定
    - ERROR：错误
    - DELETING：正在删除
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GA ListHealthChecks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GA ListHealthChecks --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "endpoint_group_id": "value",
    "id": "value",
    "limit": 1,
    "marker": "value",
    "page_reverse": true,
    "status": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GA ListHealthChecks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "health_checks": [
    {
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
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": "c2b210b2-60c4-449d-91e2-9e9ea1dd7442"
  },
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
