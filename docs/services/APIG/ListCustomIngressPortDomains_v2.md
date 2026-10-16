# ListCustomIngressPortDomains

查询实例指定的自定义入方向端口绑定的域名信息。

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/custom-ingress-ports/{{ingress_port_id}}/domains`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ingress_port_id
    required    string    path    实例自定义入方向端口ID。
  --instance_id
    required    string    path    实例ID，在API网关控制台的“实例信息”中获取。
  --domain_name
    optional    string    query    使用入方向端口的域名。
  --limit
    optional    integer    query    每页显示的条目数量，条目数量小于等于0时，自动转换为20，条目数量大于500时，自动转换为500
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询，偏移量小于0时，自动转换为0
```

## 请求示例

1. 执行 `hcloud APIG ListCustomIngressPortDomains/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG ListCustomIngressPortDomains/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "ingress_port_id": "value",
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "domain_name": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud APIG ListCustomIngressPortDomains/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  size
    integer    本次返回的列表长度
  total
    integer    满足条件的记录数
  domain_infos.[N].group_id
    string    入方向端口绑定的API分组编号。
  domain_infos.[N].group_name
    string    入方向端口绑定的API分组名称。
  domain_infos.[N].domain_name
    string    入方向端口绑定的域名。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "domain_infos": [
    {
      "domain_name": "test.com",
      "group_id": "73c58022f20d495aa18885d718647f09",
      "group_name": "group_01"
    }
  ],
  "size": 1,
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2012",
  "error_msg": "Invalid parameter value,parameterName:ingress_port_id. Please refer to the support documentation"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "APIG.1005",
  "error_msg": "No permissions to request this method"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
