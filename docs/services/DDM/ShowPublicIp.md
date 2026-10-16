# ShowPublicIp

获取DDM实例绑定的弹性公网IP信息

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/public-ips`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    DDM实例ID。
  --limit
    optional    integer    query    分页参数：每页多少条 [大于0且小于等于128]。默认值是10。
  --offset
    optional    integer    query    分页参数：起始值 [大于等于0] 。默认值是0。
```

## 请求示例

```bash
hcloud DDM ShowPublicIp --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    总数。
  public_ip_list.[N].id
    string    弹性公网IP唯一标识。
  public_ip_list.[N].type
    string    弹性公网IP的类型。
  public_ip_list.[N].public_ip
    string    弹性公网IP的地址。
  public_ip_list.[N].private_ip
    string    绑定弹性公网IP的私有IP地址。
  public_ip_list.[N].binding_entity_id
    string    绑定弹性公网IP的实体ID。
  public_ip_list.[N].binding_entity_name
    string    绑定弹性公网IP的实体名称。
  public_ip_list.[N].binding_entity_type
    string    绑定弹性公网IP的实体类型（目前只支持绑定node）。
  public_ip_list.[N].group_id
    string    绑定弹性公网IP的组ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "public_ip_list": [
    {
      "binding_entity_id": "b25495e4cbc14fa4a3869bb7f9c8ff58no09",
      "binding_entity_name": "ddm-test-000201_node_01",
      "binding_entity_type": "node",
      "group_id": "b2018d680f5146099251bccc0b82845cgr09",
      "id": "243a21f1-2e34-4240-b0aa-53236badb84a",
      "private_ip": "172.16.0.147",
      "public_ip": "10.154.217.126",
      "type": "5_bgp"
    }
  ],
  "total_count": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.280001",
  "error_msg": "Parameter error."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.280001",
  "error_msg": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
