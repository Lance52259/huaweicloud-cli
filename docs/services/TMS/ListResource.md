# ListResource

根据标签过滤资源。

- 云服务：TMS（TMS）
- 接口版本：v1
- 请求方式：`POST /v1.0/resource-instances/filter`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --resource_types.[N]
    required    array<string>    body    资源类型， 此参数为可输入的值（区分大小写）。例如：ecs,scaling_group, images, disk,vpcs,security-groups, shared_bandwidth,eip, cdn等，具体请参见“附录-标签支持的资源类型”章节。
  --tags.[N].key
    required    string    body    键。
    最大长度36个字符。 字符集：A-Z，a-z ， 0-9，‘-’，‘_’，UNICODE字符（\u4E00-\u9FFF）。
  --tags.[N].values.[N]
    required    array<string>    body    值列表。
    每个值最大长度43个字符，可以为空字符串。 字符集：A-Z，a-z ， 0-9，‘.’，‘-’，‘_’，UNICODE字符（\u4E00-\u9FFF）。
  --limit
    optional    integer    body    查询记录数，不传默认为200，limit最多为200, 最小值为1。
  --offset
    optional    integer    body    索引位置， 从offset指定的下一条数据开始查询，必须为数字，不能为负数，默认为0。
  --project_id
    optional    string    body    项目ID，resource_type为region级别服务时为必选项。
  --without_any_tag
    optional    boolean    body    是否仅查询未带标签的资源。该字段为true时查询不带标签的资源。
```

## 请求示例

1. 执行 `hcloud TMS ListResource --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud TMS ListResource --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "limit": 1,
    "offset": 1,
    "project_id": "value",
    "resource_types": [
      {}
    ],
    "tags": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ],
    "without_any_tag": true
  }
}
```

```bash
hcloud TMS ListResource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resources.[N].project_id
    string    ProjectID
  resources.[N].project_name
    string    Project名称
  resources.[N].resource_detail
    object    资源详情
  resources.[N].resource_id
    string    资源ID
  resources.[N].resource_name
    string    资源名称
  resources.[N].resource_type
    string    资源类型
  resources.[N].tags.[N].key
    string    键。
    最大长度36个字符。 字符集：A-Z，a-z ， 0-9，‘-’，‘_’，UNICODE字符（\u4E00-\u9FFF）。
  resources.[N].tags.[N].value
    string    值。
    每个值最大长度43个字符，可以为空字符串。 字符集：A-Z，a-z ， 0-9，‘.’，‘-’，‘_’，UNICODE字符（\u4E00-\u9FFF）。
  errors.[N].error_code
    string    错误码
  errors.[N].error_msg
    string    错误描述
  errors.[N].project_id
    string    ProjectID
  errors.[N].resource_type
    string    资源类型
  total_count
    integer    标签下的资源总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "errors": [
    {
      "error_code": "TMS.0002",
      "error_msg": "Bad request",
      "project_id": "e1eb7c40cbea4c8389cde527594a306d",
      "resource_type": "disk"
    }
  ],
  "resources": [
    {
      "project_id": "e1eb7c40cbea4c8389cde527594a306d",
      "project_name": "XXXX",
      "resource_id": "b621f5ae-b5c1-49d7-a660-752c445434b4",
      "resource_name": "lhj1-volume-0001",
      "resource_type": "disk",
      "tags": [
        {
          "key": "ENV",
          "value": "dev"
        }
      ]
    },
    {
      "project_id": "e1eb7c40cbea4c8389cde527594a306d",
      "project_name": "XXXX",
      "resource_id": "87c9edc9-f66c-48b8-a22f-372b2e22d579",
      "resource_name": "lhj2-volume-0002",
      "resource_type": "disk",
      "tags": [
        {
          "key": "prod",
          "value": "disk"
        }
      ]
    }
  ],
  "total_count": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
