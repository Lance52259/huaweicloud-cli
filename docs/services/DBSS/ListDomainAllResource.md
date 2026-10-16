# ListDomainAllResource

云脑链接器获取资源列表

- 云服务：DBSS（DBSS）
- 接口版本：v1
- 请求方式：`GET /v1/resource-manager/domains/{{domain_id}}/all-resources/{{region_id}}/{{resource_type}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    **参数解释**：
    账户ID。 通过调用IAM服务[查询IAM用户详情]接口获取
    **约束限制**：
    不涉及
    **取值范围**：
    以IAM服务[查询IAM用户详情]接口值为准。
    **默认取值**：
    不涉及
  --region_id
    required    string    path    **参数解释**：
     以当前region id为准
    **约束限制**：
    不涉及
    **取值范围**：
    以当前region id为准
    **默认取值**：
    以当前region id为准
  --resource_type
    required    string    path    **参数解释**：
     资源类型
    **约束限制**：
    不涉及
    **取值范围**：
     - cloudservers: 审计
     - dbEncrypt: 加密
     - dbOm: 运维
    **默认取值**：
    不涉及
  --limit
    optional    integer    query    **参数解释**：
     每页条数
    **约束限制**：
     正整数
    **取值范围**：
     大于0，小于等于100
    **默认取值**：
     100
  --marker
    optional    string    query    **参数解释**：
     分页下一页标志位
    **约束限制**：
     以列表查询接口返回为准
    **取值范围**：
     不涉及
    **默认取值**：
     不涉及
```

## 请求示例

1. 执行 `hcloud DBSS ListDomainAllResource --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DBSS ListDomainAllResource --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "domain_id": "value",
    "region_id": "value",
    "resource_type": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value"
  }
}
```

```bash
hcloud DBSS ListDomainAllResource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  page_info.current_count
    integer    当前页数量
  page_info.next_marker
    string    下一页分隔标识位
  resources.[N].tags.[N].key
    string    标签KEY
  resources.[N].tags.[N].value
    string    标签value
  resources.[N].affected_resources.[N].affected_attached_domain_id
    string    被防护对象账户ID
  resources.[N].affected_resources.[N].affected_attached_project_id
    string    被防护对象项目ID
  resources.[N].affected_resources.[N].affected_head.alias
    string    数据库实例别名
  resources.[N].affected_resources.[N].affected_head.datastore.type
    string    数据库类型
  resources.[N].affected_resources.[N].affected_head.datastore.version
    string    数据库版本
  resources.[N].affected_resources.[N].affected_head.db_ip
    string    数据库IP
  resources.[N].affected_resources.[N].affected_head.db_name
    string    数据库名称
  resources.[N].affected_resources.[N].affected_head.db_port
    string    数据库端口
  resources.[N].affected_resources.[N].affected_head.db_user_list.[N].user_name
    string    用户名称
  resources.[N].affected_resources.[N].affected_head.db_user_list.[N].user_permission
    string    用户权限
  resources.[N].affected_resources.[N].affected_head.provider
    string    云服务名称，云上数据库服务，如：rds
  resources.[N].affected_resources.[N].affected_head.rds_id
    string    rds数据库ID
  resources.[N].affected_resources.[N].affected_head.status
    string    数据库状态
  resources.[N].affected_resources.[N].affected_head.type
    string    数据库类型
  resources.[N].affected_resources.[N].affected_properties
    object    资源扩展信息
  resources.[N].affected_resources.[N].affected_protected_id
    string    被防护(受影响）对象在防线系统内唯一ID
  resources.[N].affected_resources.[N].affected_subtype
    string    被防护(受影响）对象子类型: 固定为：DB
  resources.[N].affected_resources.[N].affected_type
    string    被防护(受影响）对象类型，数据库资产，固定为：Data
  resources.[N].affected_resources.[N].affected_urn
    string    被防护对象urn
  resources.[N].affected_resources.[N].affected_urnext
    string    被防护对象URN扩展
  resources.[N].affected_resources.[N].affected_value
    string    被防护(受影响）对象值，云下数据库同affectedProtectedId，云上不传
  resources.[N].create_time
    string    创建时间
  resources.[N].description
    string    资源描述
  resources.[N].environment.domain_id
    string    账户ID
  resources.[N].environment.ep_id
    string    企业项目ID
  resources.[N].environment.ep_name
    string    企业项目名称
  resources.[N].environment.project_id
    string    项目ID
  resources.[N].environment.region_id
    string    regionID
  resources.[N].name
    string    资源名称
  resources.[N].provider
    string    所属云服务，dbss
  resources.[N].resource_id
    string    资源ID
  resources.[N].security_group_id
    string    安全组ID
  resources.[N].subnet_id
    string    子网ID
  resources.[N].type
    string    资源类型
      - cloudservers: 审计
      - dbEncrypt: 加密
      - dbOm: 运维
  resources.[N].update_time
    string    更新时间
  resources.[N].urn
    string    资源URN
  resources.[N].urnext
    string    资源URN扩展
  resources.[N].vpc_id
    string    VPC ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 10,
    "next_marker": "nextid"
  },
  "resources": [
    {
      "affected_resources": [
        {
          "affected_attached_domain_id": "string",
          "affected_attached_project_id": "string",
          "affected_head": {
            "alias": "string",
            "datastore": {
              "type": "string",
              "version": "string"
            },
            "db_ip": "string",
            "db_name": "string",
            "db_port": "string",
            "db_user_list": [
              {
                "user_name": "string",
                "user_permission": "string"
              }
            ],
            "provider": "string",
            "rds_id": "string",
            "status": "string",
            "type": "string"
          },
          "affected_properties": {},
          "affected_protected_id": "string",
          "affected_subtype": "string",
          "affected_type": "string",
          "affected_urn": "string",
          "affected_urnext": "string",
          "affected_value": "string"
        }
      ],
      "create_time": "string",
      "description": "string",
      "environment": {
        "domain_id": "string",
        "ep_id": "string",
        "ep_name": "string",
        "project_id": "string",
        "region_id": "string"
      },
      "name": "DBSS-001",
      "provider": "dbss",
      "resource_id": "asdfasd-asdfasd-asdfas-asdfas",
      "security_group_id": "asdfasd-ddddadfa-asdfasd-asdfas",
      "subnet_id": "string",
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ],
      "type": "string",
      "update_time": "string",
      "urn": "string",
      "urnext": "string",
      "vpc_id": "string"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
