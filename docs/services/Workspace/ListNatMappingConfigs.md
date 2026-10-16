# ListNatMappingConfigs

查询租户的NAT映射配置项。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/nat-mapping-configs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --site_id
    optional    string    query    站点ID。如不传默认返回第一个站点的NAT映射配置信息。
```

## 请求示例

```bash
hcloud Workspace ListNatMappingConfigs --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  site_id
    string    站点ID。
  nat_on
    boolean    是否开启nat映射。
  vag_ips.[N]
    array<string>    vag Ip列表。
  nat_vag_maps.[N].nat_map_type
    string    NAT映射类型。
    - PORT:端口映射.
    - HOST:地址映射.
  nat_vag_maps.[N].nat_map_value
    string    nat_map_type为PORT时表示端口,取值9443/9445.
    nat_map_type为HOST时表示接入地址.
  nat_vag_maps.[N].nat_ip
    string    nat Ip。
  nat_vag_maps.[N].nat_port
    string    nat端口。
  nat_vag_maps.[N].vag_ip
    string    vag Ip。
  nat_vag_maps.[N].vag_port
    string    vag端口。
  nat_vag_maps.[N].access_filter_type
    integer    是否支持标签、企业项目管理。0表示不开启，1表示开启。
  nat_vag_maps.[N].enterprise_project_id
    string    企业项目ID。
  nat_vag_maps.[N].assist_auth_enabled
    boolean    地址映射的辅助认证的开关
  nat_vag_maps.[N].tags.[N].key
    string    标签的键，不能为空，最大长度128个unicode字符。标签的键可以包含任意语种字母、数字、空格和_.:=+-@，但首尾不能含有空格，不能以_sys_开头。
  nat_vag_maps.[N].tags.[N].value
    string    标签的值，最大长度43个unicode字符。标签的值可以包含任意语种字母、数字、空格和_.:=+-@，但首尾不能含有空格。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "site_id": "0e2dae94-23ff-449a-bb9c-1b808cf2106d"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
