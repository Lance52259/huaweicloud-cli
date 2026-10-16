# ListSecurityGroups

查询某租户下的安全组列表

- 云服务：VPC（VPC）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/vpc/security-groups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --description
    optional    array<string>    query    功能说明：安全组描述新增。可以使用该字段精确过滤安全组，支持传入多个描述进行过滤
  --enterprise_project_id
    optional    string    query    功能说明：企业项目ID。可以使用该字段过滤某个企业项目下的安全组。
    取值范围：最大长度36字节，带“-”连字符的UUID格式，或者是字符串“0”。“0”表示默认企业项目。
    约束：若需要查询当前用户所有有权限查看企业项目绑定的安全组，请传参all_granted_eps。
  --id
    optional    array<string>    query    功能说明：安全组资源ID。可以使用该字段精确过滤安全组，支持多个ID
  --limit
    optional    integer    query    功能说明：每页返回的个数
    取值范围：0-2000
  --marker
    optional    string    query    分页查询起始的资源ID，为空时查询第一页
  --name
    optional    array<string>    query    功能说明：安全组名称。可以使用该字段精确过滤满足条件的安全组，支持传入多个name过滤
```

## 请求示例

1. 执行 `hcloud VPC ListSecurityGroups/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPC ListSecurityGroups/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "description": [
      "value1"
    ],
    "enterprise_project_id": "value",
    "id": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "name": [
      "value1"
    ]
  }
}
```

```bash
hcloud VPC ListSecurityGroups/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  security_groups.[N].id
    string    功能描述：安全组对应的唯一标识
    取值范围：带“-”的标准UUID格式
  security_groups.[N].name
    string    功能说明：安全组名称
    取值范围：1-64个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
  security_groups.[N].description
    string    功能说明：安全组的描述信息
    取值范围：0-255个字符，不能包含“<”和“>”
  security_groups.[N].project_id
    string    功能说明：安全组所属的项目ID
  security_groups.[N].created_at
    string    功能说明：安全组创建时间
    取值范围：UTC时间格式：yyyy-MM-ddTHH:mm:ss
  security_groups.[N].updated_at
    string    功能说明：安全组更新时间
    取值范围：UTC时间格式：yyyy-MM-ddTHH:mm:ss
  security_groups.[N].enterprise_project_id
    string    功能说明：安全组所属的企业项目ID。
    取值范围：最大长度36字节，带“-”连字符的UUID格式，或者是字符串“0”。“0”表示默认企业项目。
  security_groups.[N].tags.[N].key
    string    功能说明：标签键
    约束：同一资源的key值不能重复。
  security_groups.[N].tags.[N].value
    string    功能说明：标签值
  request_id
    string    请求ID
  page_info.previous_marker
    string    当前页第一条记录
  page_info.current_count
    integer    当前页总数
  page_info.next_marker
    string    当前页最后一条记录，最后一页时无next_marker字段
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 2,
    "previous_marker": "0552091e-b83a-49dd-88a7-4a5c86fd9ec3"
  },
  "request_id": "d31cb32ca06f3c1a294fa24e6cbc5a56",
  "security_groups": [
    {
      "created_at": "2019-10-16T11:11:14Z",
      "description": "~！@#￥",
      "enterprise_project_id": "0",
      "id": "0552091e-b83a-49dd-88a7-4a5c86fd9ec3",
      "name": "Sys-FullAccess--",
      "project_id": "060576782980d5762f9ec014dd2f1148",
      "updated_at": "2020-03-25T10:53:46Z"
    },
    {
      "created_at": "2019-12-03T09:02:11Z",
      "description": "通用Web服务器，默认放通22、3389、80、443端口和ICMP协议。适用于需要远程登录、公网ping及用于网站服务的云服务器场景。",
      "enterprise_project_id": "0",
      "id": "0b8cb773-197c-4c91-94f1-e051f0563e5a",
      "name": "test-sg",
      "project_id": "060576782980d5762f9ec014dd2f1148",
      "updated_at": "2019-12-03T09:02:11Z"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
