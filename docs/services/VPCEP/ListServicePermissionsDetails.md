# ListServicePermissionsDetails

查询当前用户下终端节点服务的白名单列表。
说明
本账号默认在当前用户下终端节点服务的白名单中。

- 云服务：VPCEP（VPCEP）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/vpc-endpoint-services/{{vpc_endpoint_service_id}}/permissions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --vpc_endpoint_service_id
    required    string    path    终端节点服务的ID。
  --limit
    optional    integer    query    查询返回终端节点服务的白名单数量限制，即每页返回的个数。
    取值范围：0~500，取值一般为10，20或者50，默认为10。
  --offset
    optional    integer    query    偏移量。
    偏移量为一个大于0小于终端节点服务总个数的整数，
    表示从偏移量后面的终端节点服务开始查询。
  --permission
    optional    string    query    权限账号ID，格式为“iam:domain::domain_id”。
    其中“domain_id”为授权用户的账号ID，
    例如“iam:domain::6e9dfd51d1124e8d8498dce894923a0d”，支持模糊搜索。
  --sort_dir
    optional    string    query    查询结果中白名单列表的排序方式，取值为：
     - desc：降序排序
     - asc：升序排序
    默认值为desc。
  --sort_key
    optional    string    query    查询结果中终端节点服务列表的排序字段，取值为：
     - create_at：终端节点服务的创建时间
     - update_at：终端节点服务的更新时间
    默认值为create_at。
```

## 请求示例

1. 执行 `hcloud VPCEP ListServicePermissionsDetails --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPCEP ListServicePermissionsDetails --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "vpc_endpoint_service_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "permission": "value",
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

```bash
hcloud VPCEP ListServicePermissionsDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  permissions.[N].id
    string    permission的ID，唯一标识。
  permissions.[N].permission
    string    permission列表。
    权限格式为：
    - iam:domain::domain_id。其中：
    “iam:domain::”为固定格式，“domain_id”为可连接用户的账号ID。
    domain_id类型支持输入包括“a~z”、“A~Z”、“0~9”或者“*”，最大长度可以传64。
    
    - organizations:orgPath::org_path。其中：
    “organizations:orgPath::”为固定格式，org_path为可连接用户的组织路径。
    org_path类型支持“a~z”、“A~Z”、“0~9”、“/-*?”或者“*”，最大长度可以传1024。
    
    “*”表示所有终端节点可连接。
    示例：
    - iam:domain::6e9dfd51d1124e8d8498dce894923a0dd
    - organizations:orgPath::o-3j59d1231uprgk9yuvlidra7zbzfi578/r-rldbu1vmxdw5ahdkknxnvd5rgag77m2z/ou-7tuddd8nh99rebxltawsm6qct5z7rklv/*
  permissions.[N].permission_type
    string    终端节点服务白名单类型。
     - domainId：基于账户ID配置终端节点服务白名单。
     - orgPath：基于账户所在组织路径配置终端节点服务白名单。
  permissions.[N].created_at
    string    白名单的添加时间。
    采用UTC时间格式，格式为：YYYY-MM-DDTHH:MM:SSZ
  total_count
    integer    满足查询条件的终端节点服务的白名单总条数，不受分页（即limit、offset参数）影响。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "permissions": [
    {
      "created_at": "2018-10-18T13:26:40Z",
      "id": "f2659906-c622-480a-83e9-ef42bdb67b90",
      "permission": "*"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
