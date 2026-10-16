# ListAccelerators

查询全球加速器列表。

- 云服务：GA（GA）
- 接口版本：v1
- 请求方式：`GET /v1/accelerators`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --enterprise_project_id
    optional    string    query    租户的企业项目id。
  --id
    optional    string    query    资源ID。
  --limit
    optional    integer    query    分页查询每页的资源个数。如果不设置，则默认为500。
  --marker
    optional    string    query    分页查询的起始的资源ID，表示上一页最后一条查询资源记录的ID。不指定时表示查询第一页。
    必须与limit一起使用。
  --name
    optional    string    query    资源名称，取值范围：0~64个字符之间，只能由数字、字母、中划线和中文组成。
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

1. 执行 `hcloud GA ListAccelerators --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GA ListAccelerators --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "enterprise_project_id": "value",
    "id": "value",
    "limit": 1,
    "marker": "value",
    "name": "value",
    "page_reverse": true,
    "status": "value"
  }
}
```

```bash
hcloud GA ListAccelerators --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "accelerators": [
    {
      "created_at": "2019-01-08T01:21:37.151Z",
      "description": "accelerator description",
      "domain_id": "99a3fff0d03c428eac3678da6a7d0f24",
      "enterprise_project_id": "0aad99bc-f5f6-4f78-8404-c598d76b0ed2",
      "flavor_id": "00000000-0000-0000-0000-000000000000",
      "frozen_info": {
        "effect": 1,
        "scene": [
          "ARREAR",
          "POLICE"
        ],
        "status": 2
      },
      "id": "ac1bf54f-6a23-4074-af77-800648d25bc8",
      "ip_sets": [
        {
          "area": "OUTOFCM",
          "ip_address": "208.188.100.1",
          "ip_type": "IPV4"
        }
      ],
      "name": "acceleratorName",
      "status": "ACTIVE",
      "tags": [
        {
          "key": "tagKey",
          "value": "tagValue"
        }
      ],
      "updated_at": "2019-01-08T01:21:37.151Z"
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": "ac1bf54f-6a23-4074-af77-800648d25bc8"
  },
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
