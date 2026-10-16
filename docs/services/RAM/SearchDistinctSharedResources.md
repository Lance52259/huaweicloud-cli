# SearchDistinctSharedResources

检索您添加到资源共享或被共享给您的不同资源。

- 云服务：RAM（RAM）
- 接口版本：v1
- 请求方式：`POST /v1/shared-resources/search-distinct-resource`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --resource_owner
    required    string    body    指定资源共享实例的所有者（self或者other-accounts）。
  --limit
    optional    integer    body    分页页面的最大值。
  --marker
    optional    string    body    页面标记。
  --principal
    optional    string    body    指定资源使用者。
  --resource_ids.[N]
    optional    array<string>    body    指定资源ID。
  --resource_region
    optional    string    body    资源所在的区域。
  --resource_urns.[N]
    optional    array<string>    body    指定资源URN的列表。
```

## 请求示例

1. 执行 `hcloud RAM SearchDistinctSharedResources --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RAM SearchDistinctSharedResources --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "limit": 1,
    "marker": "value",
    "principal": "value",
    "resource_ids": [
      {}
    ],
    "resource_owner": "value",
    "resource_region": "value",
    "resource_urns": [
      {}
    ]
  }
}
```

```bash
hcloud RAM SearchDistinctSharedResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "distinct_shared_resources": [
    {
      "resource_type": "string",
      "resource_urn": "string",
      "updated_at": "2022-09-19T02:32:48.943Z"
    }
  ],
  "page_info": {
    "current_count": 2000,
    "next_marker": "string",
    "previous_marker": "string"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
