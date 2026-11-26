# BatchCancelAuthorizationInterface

批量取消授权接口

- 云服务：LakeFormation（LakeFormation）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/instances/{{instance_id}}/policies/revoke`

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

执行 `hcloud LakeFormation BatchCancelAuthorizationInterface --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LakeFormation BatchCancelAuthorizationInterface --skeleton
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
hcloud LakeFormation BatchCancelAuthorizationInterface --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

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
