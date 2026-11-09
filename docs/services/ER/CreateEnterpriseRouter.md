# CreateEnterpriseRouter

创建企业路由器实例，如果使能默认关联路由表或使能默认传递路由表，那么系统会默认创建一张路由表，作为默认关联路由表或默认传递路由表。

- 云服务：ER（ER）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/enterprise-router/instances`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud ER CreateEnterpriseRouter --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ER CreateEnterpriseRouter --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "instance": {
      "asn": 0,
      "auto_accept_shared_attachments": true,
      "availability_zone_ids": [
        {}
      ],
      "charge_mode": "postPaid",
      "description": "string",
      "enable_default_association": true,
      "enable_default_propagation": true,
      "enterprise_project_id": "string",
      "name": "string",
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ]
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ER CreateEnterpriseRouter --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  instance.id
    string    企业路由器实例的ID
  instance.name
    string    企业路由器实例名称
  instance.description
    string    企业路由器实例描述信息
  instance.state
    string    运行状态
  instance.tags.[N].key
    string    标签键，最大长度36个unicode字符，格式为大小写字母，数字，中划线“-”，下划线“_”，中文。
  instance.tags.[N].value
    string    标签值，最大长度43个unicode字符，格式为大小写字母，数字，中划线“-”，下划线“_”，点“.”，中文。
  instance.charge_mode
    string    计费模式 按需
  instance.created_at
    string    创建时间
  instance.updated_at
    string    更新时间
  instance.enterprise_project_id
    string    企业项目ID
  instance.project_id
    string    项目ID
  instance.asn
    integer    企业路由器实例的BGP AS号
  instance.enable_default_propagation
    boolean    是否开启默认路由表传播，默认false不开启
  instance.enable_default_association
    boolean    是否开启默认路由表关联，默认false不开启
  instance.default_propagation_route_table_id
    string    默认传播路由表id
  instance.default_association_route_table_id
    string    默认关联路由表id
  instance.availability_zone_ids.[N]
    array<string>    企业路由器所在可用区信息
  instance.auto_accept_shared_attachments
    boolean    是否自动接受共享连接创建，默认false不开启
  instance.domain_id
    string    domain id
  request_id
    string    请求ID
```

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
