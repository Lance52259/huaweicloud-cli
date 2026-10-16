# ListFirewall

查询网络ACL列表

- 云服务：VPC（VPC）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/vpc/firewalls`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --admin_state_up
    optional    boolean    query    ACL是否启用
  --enterprise_project_id
    optional    array<string>    query    功能说明：企业项目ID。可以使用该字段过滤某个企业项目下的ACL。
    
    取值范围：最大长度36字节，带“-”连字符的UUID格式，或者是字符串“0”。“0”表示默认企业项目。若需要查询当前用户所有企业项目绑定的ACL，请传参all_granted_eps。
  --id
    optional    array<string>    query    ACL唯一标识，填写后接口按照id进行过滤，支持多id同时过滤
  --limit
    optional    integer    query    功能说明：每页返回的个数
    取值范围：0~2000
  --marker
    optional    string    query    分页查询起始的资源ID，为空时查询第一页
  --name
    optional    array<string>    query    ACL名称，填写后按照名称进行过滤，支持多名称同时过滤
  --status
    optional    string    query    ACL的状态
```

## 请求示例

1. 执行 `hcloud VPC ListFirewall/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPC ListFirewall/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "admin_state_up": true,
    "enterprise_project_id": [
      "value1"
    ],
    "id": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "name": [
      "value1"
    ],
    "status": "value"
  }
}
```

```bash
hcloud VPC ListFirewall/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  firewalls.[N].id
    string    功能说明：ACL唯一标识
    取值范围：合法UUID的字符串
  firewalls.[N].name
    string    功能说明：ACL名称
    取值范围：0-64个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
  firewalls.[N].description
    string    功能说明：ACL描述信息
    取值范围：0-255个字符
    约束：不能包含“<”和“>”。
  firewalls.[N].project_id
    string    功能说明：资源所属项目ID
  firewalls.[N].created_at
    string    功能说明：ACL创建时间
    取值范围：UTC时间格式：yyyy-MM-ddTHH:mm:ss；系统自动生成
  firewalls.[N].updated_at
    string    功能描述：ACL最近一次更新资源的时间
    取值范围：UTC时间格式：yyyy-MM-ddTHH:mm:ss；系统自动生成
  firewalls.[N].admin_state_up
    boolean    功能说明：ACL是否开启
    取值范围：true表示ACL开启；false表示ACL关闭
  firewalls.[N].status
    string    功能说明：网络ACL的状态
  firewalls.[N].enterprise_project_id
    string    功能说明：ACL企业项目ID。
    取值范围：最大长度36字节，带“-”连字符的UUID格式，或者是字符串“0”。“0”表示默认企业项目。
  firewalls.[N].tags.[N].key
    string    功能说明：标签键
    约束：同一资源的key值不能重复。
  firewalls.[N].tags.[N].value
    string    功能说明：标签值
  firewalls.[N].associations.[N].virsubnet_id
    string    功能说明：ACL绑定的子网ID
  firewalls.[N].type
    string    参数解释：
    网络ACL支持绑定的子网类型。
    取值范围：
    normal：默认值，表示网络ACL支持绑定普通子网。
    CloudDCN：表示网络ACL支持绑定CloudDCN子网。
  page_info.previous_marker
    string    当前页第一条记录
  page_info.current_count
    integer    当前页总数
  page_info.next_marker
    string    当前页最后一条记录，最后一页时无next_marker字段
  request_id
    string    请求ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "firewalls": [
    {
      "admin_state_up": true,
      "associations": [
        {
          "virsubnet_id": "8359e5b0-353f-4ef3-a071-98e67a34a143"
        }
      ],
      "created_at": "2022-04-07T07:30:46",
      "description": "network_acl_test1",
      "enterprise_project_id": "158ad39a-dab7-45a3-9b5a-2836b3cf93f9",
      "id": "e9a7731d-5bd9-4250-a524-b9a076fd5629",
      "name": "network_acl_test1",
      "project_id": "9476ea5a8a9849c38358e43c0c3a9e12",
      "status": "ACTIVE",
      "tags": [],
      "updated_at": "2022-04-07T07:30:46"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
