# BatchAuthorizeInterface

批量授权接口

- 云服务：LakeFormation（LakeFormation）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/instances/{{instance_id}}/policies/grant`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    instance id
  --effect
    required    boolean    body    拒绝/允许
  --permissions.[N]
    required    array<string>    body    权限列表
  --principal_list.[N].principal_name
    required    string    body    主体名
  --principal_list.[N].principal_source
    required    string    body    主体来源
    IAM云用户
    SAML联邦
    LDAP ld用户
    LOCAL 本地用户
  --principal_list.[N].principal_type
    required    string    body    主体类型
    USER用户
    GROUP组
    ROLE角色
    SHARE共享
    OTHER其它
  --resource.type
    required    string    body    resource type
  --conditions
    optional    string    body    条件
  --data_filter
    optional    string    body    行过滤
  --data_mask
    optional    string    body    列掩码
  --data_mask_type
    optional    string    body    data mask type：REDACT修订， HASH哈希加密，PARTIAL_MASK部分掩码，NULLIFY用NULL值替换原值，UNMASKED原样显示，DATA_ONLY_SHOW_YEAR仅显示日期字符串的年份部分，CUSTOM自定义脱敏规则。
  --grant_able_permissions.[N]
    optional    array<string>    body    可传递的权限列表
  --parameters.{*}
    optional    string    body    参数。
  --resource.catalogs.[N].databases.[N].datasets.[N].name
    optional    string    body    数据集名称。只能包含中文、字母、数字和_*-特殊字符，且长度为1~256。
  --resource.catalogs.[N].databases.[N].functions.[N].name
    optional    string    body    function name
  --resource.catalogs.[N].databases.[N].name
    optional    string    body    数据库名
  --resource.catalogs.[N].databases.[N].tables.[N].columns.column_name.[N]
    optional    array<string>    body    列名
  --resource.catalogs.[N].databases.[N].tables.[N].columns.filter
    optional    string    body    是否排除：Include包含,Exclude排除
  --resource.catalogs.[N].databases.[N].tables.[N].name
    optional    string    body    table name
  --resource.catalogs.[N].models.[N].name
    optional    string    body    模型名称。只能包含字母、数字、下划线、中划线，且长度为1~256个字符。
  --resource.catalogs.[N].name
    optional    string    body    catalog名
  --resource.uris.[N]
    optional    array<string>    body    路径地址
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud LakeFormation BatchAuthorizeInterface --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LakeFormation BatchAuthorizeInterface --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "conditions": "ip=127.0.0.1",
    "data_filter": "c1 \u003c 0",
    "data_mask": "Include:c1,c2:mask",
    "data_mask_type": "PARTIAL_MASK",
    "effect": true,
    "grant_able_permissions": [
      {}
    ],
    "parameters": {
      "{*}": "value"
    },
    "permissions": [
      {}
    ],
    "principal_list": [
      {
        "principal_name": "user1",
        "principal_source": "IAM",
        "principal_type": "USER"
      }
    ],
    "resource": {
      "catalogs": [
        {
          "databases": [
            {
              "datasets": [
                {
                  "name": "dataset1"
                }
              ],
              "functions": [
                {
                  "name": "string"
                }
              ],
              "name": "db1",
              "tables": [
                {
                  "columns": {
                    "column_name": [
                      {}
                    ],
                    "filter": "Include"
                  },
                  "name": "tb1"
                }
              ]
            }
          ],
          "models": [
            {
              "name": "model1"
            }
          ],
          "name": "catalog1"
        }
      ],
      "type": "CATALOG",
      "uris": [
        {}
      ]
    }
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud LakeFormation BatchAuthorizeInterface --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  policies.[N].project_id
    string    项目id
  policies.[N].instance_id
    string    实例id
  policies.[N].principal_type
    string    主体类型，USER-用户,GROUP-组,ROLE-角色,SHARE-共享,OTHER-其它
  policies.[N].principal_source
    string    主体来源，IAM-云,SAML-联邦,LDAP-权限策略,LOCAL-本地,OTHER-其它
  policies.[N].principal_name
    string    主体名
  policies.[N].resource.catalogs.[N].databases.[N].name
    string    数据库名
  policies.[N].resource.catalogs.[N].databases.[N].tables.[N].columns.column_name.[N]
    array<string>    列名
  policies.[N].resource.catalogs.[N].databases.[N].tables.[N].columns.filter
    string    是否排除：Include包含,Exclude排除
  policies.[N].resource.catalogs.[N].databases.[N].tables.[N].name
    string    table name
  policies.[N].resource.catalogs.[N].databases.[N].functions.[N].name
    string    function name
  policies.[N].resource.catalogs.[N].databases.[N].datasets.[N].name
    string    数据集名称。只能包含中文、字母、数字和_*-特殊字符，且长度为1~256。
  policies.[N].resource.catalogs.[N].name
    string    catalog名
  policies.[N].resource.catalogs.[N].models.[N].name
    string    模型名称。只能包含字母、数字、下划线、中划线，且长度为1~256个字符。
  policies.[N].resource.uris.[N]
    array<string>    路径地址
  policies.[N].resource.type
    string    resource type
  policies.[N].resource_name
    string    要求用点分格式进行分割
  policies.[N].permissions.[N]
    array<string>    权限列表
  policies.[N].grant_able_permissions.[N]
    array<string>    可以传递的权限列表
  policies.[N].created_time
    integer    创建时间
  policies.[N].condition
    string    条件信息
  policies.[N].obligation
    string    obligation，义务，当前包含data filter和data mask
  policies.[N].authorization_paths.[N]
    array<string>    路径地址
  policies.[N].access_policy_type
    string    权限策略类型：DEFAULT-普通策略、ROW_FILTER-行过滤权限策略、DATA_MASK-列掩码权限策略。
  policies.[N].obs_access_label
    string    OBS Access Label, 描述了该条LakeFormation权限
  policies.[N].parameters.{*}
    string    参数。
  page_info.current_count
    integer    本次返回的对象个数
  page_info.next_marker
    string    下一页查询地址
  page_info.previous_marker
    string    上一页查询地址
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 1
  },
  "policies": [
    {
      "condition": "",
      "grant_able_permissions": [],
      "instance_id": "ef5966a9-ff02-4121-bf3b-b51347844ca1",
      "obligation": "",
      "permissions": [
        "ALTER"
      ],
      "principal_name": "test",
      "principal_source": "IAM",
      "principal_type": "GROUP",
      "projectId": "aa2d97d7e62c4b7da3ffdfc11551f878",
      "resource": {
        "catalogs": [
          {
            "databases": [
              {
                "name": "db1"
              }
            ],
            "name": "hive"
          }
        ],
        "type": "DATABASE",
        "uris": []
      },
      "resource_name": "hive.db1"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "common.01000001",
  "error_msg": "failed to read http request, please check your input, code: 400, reason: Type mismatch., cause: TypeMismatchException"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error": {
    "code": "403",
    "message": "X-Auth-Token is invalid in the request",
    "title": "Forbidden"
  },
  "error_code": "403",
  "error_msg": "X-Auth-Token is invalid in the request",
  "title": "Forbidden"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "common.01000001",
  "error_msg": "response status exception, code: 404"
}
```
### 错误响应示例（HTTP 408）

```json
{
  "error_code": "common.00000408",
  "error_msg": "timeout exception occurred"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "common.00000500",
  "error_msg": "internal error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
