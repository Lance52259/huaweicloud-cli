# ShowResourceBindEnterpriseProject

查询企业项目下绑定的资源详情。

- 云服务：EPS（EPS）
- 接口版本：v1
- 请求方式：`POST /v1.0/enterprise-projects/{{enterprise_project_id}}/resources/filter`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --enterprise_project_id
    required    string    path    企业项目ID
  --resource_types.[N]
    required    array<string>    body    资源类型列表， 此参数为可输入的值（区分大小写）。例如：ecs,scaling_group, images, disk, vpcs,security-groups, shared_bandwidth,
    eip, cdn等。
  --limit
    optional    integer    body    查询记录数，不传默认为1000，limit最多为1000, 最小值为1。
  --matches.[N].key
    optional    string    body    键。有matches参数时，该字段为必填，固定为resource_name。
  --matches.[N].value
    optional    string    body    值。即资源名称，有matches参数时，该字段为必填，且默认为模糊搜索，如”message.com”。每个值最大长度255个字符。
  --offset
    optional    integer    body    索引位置， 从offset指定的下一条数据开始查询，必须为数字，不能为负数，默认为0。
  --projects.[N]
    optional    array<string>    body    项目ID列表。resource_types中包含region级别服务时为必选项。
```

## 请求示例

1. 执行 `hcloud EPS ShowResourceBindEnterpriseProject --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EPS ShowResourceBindEnterpriseProject --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "limit": 1,
    "matches": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "offset": 1,
    "projects": [
      {}
    ],
    "resource_types": [
      {}
    ]
  },
  "path": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud EPS ShowResourceBindEnterpriseProject --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resources.[N].enterprise_project_id
    string    企业项目ID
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
  errors.[N].error_code
    string    错误码
  errors.[N].error_msg
    string    错误描述
  errors.[N].project_id
    string    ProjectID
  errors.[N].resource_type
    string    资源类型
  total_count
    integer    企业项目下的资源总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "errors": [],
  "resources": [
    {
      "enterprise_project_id": "0",
      "project_id": "e1eb7c40cbea4c8389cde527594a306d",
      "project_name": "XXXX",
      "resource_detail": null,
      "resource_id": "b621f5ae-b5c1-49d7-a660-752c445434b4",
      "resource_name": "lhj1-volume-0001",
      "resource_type": "disk"
    },
    {
      "enterprise_project_id": "0",
      "project_id": "e1eb7c40cbea4c8389cde527594a306d",
      "project_name": "XXXX",
      "resource_detail": null,
      "resource_id": "87c9edc9-f66c-48b8-a22f-372b2e22d579",
      "resource_name": "lhj2-volume-0002",
      "resource_type": "disk"
    }
  ],
  "total_count": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
