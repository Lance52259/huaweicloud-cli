# CreateEnterpriseRouter

创建企业路由器实例，如果使能默认关联路由表或使能默认传递路由表，那么系统会默认创建一张路由表，作为默认关联路由表或默认传递路由表。

- 云服务：ER（ER）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/enterprise-router/instances`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Client-Token
    optional    string    header    幂等性标识
  --instance.asn
    required    integer    body    企业路由器实例的BGP AS号
  --instance.availability_zone_ids.[N]
    required    array<string>    body    企业路由器所在的可用区列表
  --instance.name
    required    string    body    企业路由器实例名称
  --instance.auto_accept_shared_attachments
    optional    boolean    body    是否开启自动接受共享连接创建，默认false不开启
  --instance.charge_mode
    optional    string    body    计费模式 按需
  --instance.description
    optional    string    body    企业路由器实例描述信息
  --instance.enable_default_association
    optional    boolean    body    是否开启默认路由表关联，默认false不开启
  --instance.enable_default_propagation
    optional    boolean    body    是否开启默认路由表传播，默认false不开启
  --instance.enterprise_project_id
    optional    string    body    企业项目ID
  --instance.tags.[N].key
    optional    string    body    标签键，最大长度36个unicode字符，格式为大小写字母，数字，中划线“-”，下划线“_”，中文。
  --instance.tags.[N].value
    optional    string    body    标签值，最大长度43个unicode字符，格式为大小写字母，数字，中划线“-”，下划线“_”，点“.”，中文。
```

## 请求示例

1. 执行 `hcloud ER CreateEnterpriseRouter --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ER CreateEnterpriseRouter --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "instance": {
      "asn": 1,
      "auto_accept_shared_attachments": true,
      "availability_zone_ids": [
        {}
      ],
      "charge_mode": "value",
      "description": "value",
      "enable_default_association": true,
      "enable_default_propagation": true,
      "enterprise_project_id": "value",
      "name": "value",
      "tags": [
        {
          "key": "value",
          "value": "value"
        }
      ]
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud ER CreateEnterpriseRouter --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "instance": {
    "asn": 64512,
    "auto_accept_shared_attachments": false,
    "availability_zone_ids": [
      "az1",
      "az2"
    ],
    "created_at": "2019-09-06 02:11:13Z",
    "default_association_route_table_id": "7f7f738f-453c-40b1-be26-28e7b9e390c1",
    "default_propagation_route_table_id": "7f7f738f-453c-40b1-be26-28e7b9e390c1",
    "description": "this is my first enterprise router",
    "enable_default_association": true,
    "enable_default_propagation": true,
    "enterprise_project_id": 0,
    "id": "94c2b814-99dc-939a-e811-ae84c61ea3ff",
    "name": "my_er",
    "project_id": "08d5a9564a704afda6039ae2babbef3c",
    "tags": [
      {
        "key": "key1",
        "value": "value1"
      }
    ],
    "updated_at": "2019-09-06 02:11:13Z"
  },
  "request_id": "14c2b814-99dc-939a-e811-ae84c61ea3f4"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
