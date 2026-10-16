# BatchCancelAuthorizationInterface

批量取消授权接口

- 云服务：LakeFormation（LakeFormation）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/instances/{{instance_id}}/policies/revoke`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
  --grant_able_permissions.[N]
    optional    array<string>    body    可传递的权限列表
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
  --resource.catalogs.[N].name
    optional    string    body    catalog名
  --resource.uris.[N]
    optional    array<string>    body    路径地址
```

## 请求示例

1. 执行 `hcloud LakeFormation BatchCancelAuthorizationInterface --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LakeFormation BatchCancelAuthorizationInterface --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "conditions": "value",
    "data_filter": "value",
    "data_mask": "value",
    "effect": true,
    "grant_able_permissions": [
      {}
    ],
    "permissions": [
      {}
    ],
    "principal_list": [
      {
        "principal_name": "value",
        "principal_source": "value",
        "principal_type": "value"
      }
    ],
    "resource": {
      "catalogs": [
        {
          "databases": [
            {
              "datasets": [
                {
                  "name": "value"
                }
              ],
              "functions": [
                {
                  "name": "value"
                }
              ],
              "name": "value",
              "tables": [
                {
                  "columns": {
                    "column_name": [
                      {}
                    ],
                    "filter": "value"
                  },
                  "name": "value"
                }
              ]
            }
          ],
          "name": "value"
        }
      ],
      "type": "value",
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

```bash
hcloud LakeFormation BatchCancelAuthorizationInterface --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
