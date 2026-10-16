# ListVpnAccessPolicies

查询VPN访问策略列表

- 云服务：VPN（VPN）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/p2c-vpn-gateways/vpn-servers/{{vpn_server_id}}/access-policies`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --vpn_server_id
    required    string    path    VPN服务端 ID
  --limit
    optional    integer    query    分页查询时每页返回的记录数量
  --marker
    optional    string    query    上一页最后一条资源记录的创建时间，为空时为查询第一页。使用说明：必须与limit一起使用。
```

## 请求示例

```bash
hcloud VPN ListVpnAccessPolicies --cli-profile=profileName --project_id=value --vpn_server_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  access_policies
    array    访问资源策略信息
  access_policies.created_at
    string    创建时间
  access_policies.description
    string    访问策略描述
  access_policies.dest_ip_cidrs
    array    目的IP网段列表
  access_policies.id
    string    访问策略ID
  access_policies.name
    string    访问策略名称
  access_policies.type
    string    访问策略类型
  access_policies.updated_at
    string    更新时间
  access_policies.user_group_id
    string    关联用户组ID
  access_policies.user_group_name
    string    关联用户组名称
  page_info
    string    -
  page_info.current_count
    integer    当前列表中资源数量
  page_info.next_marker
    string    下一页的marker，值为上一次查询响应中最后一个资源的创建时间
  request_id
    string    请求ID
  total_count
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "access_policies": [
    {
      "created_at": "2023-02-08T02:39:50.032Z",
      "description": "string",
      "dest_ip_cidrs": [
        "string"
      ],
      "id": "string",
      "name": "string",
      "type": "string",
      "updated_at": "2023-02-08T02:39:50.032Z",
      "user_group_id": "string",
      "user_group_name": "string"
    }
  ],
  "page_info": {
    "current_count": 0,
    "next_marker": "string"
  },
  "request_id": "string",
  "total_count": 0
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
