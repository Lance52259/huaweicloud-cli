# ListProjectVpcChannelsV2

查询项目下所有实例的VPC通道列表

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/apic/vpc-channels`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    optional    string    query    VPC通道的编号
  --limit
    optional    integer    query    每页显示的条目数量
  --member_group_id
    optional    string    query    后端服务器组编号
  --member_group_name
    optional    string    query    后端服务器组名称
  --member_host
    optional    string    query    后端服务地址。默认精确查询，不支持模糊查询。
  --member_port
    optional    integer    query    后端服务器端口
  --members_return
    optional    boolean    query    是否返回后端实例列表
  --name
    optional    string    query    VPC通道的名称
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询，偏移量小于0时，自动转换为0
  --precise_search
    optional    string    query    指定需要精确匹配查找的参数名称，多个参数需要支持精确匹配时参数之间使用“,”隔开。
    
    目前支持name，member_group_name。
```

## 请求示例

1. 执行 `hcloud ROMA ListProjectVpcChannelsV2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA ListProjectVpcChannelsV2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "id": "value",
    "limit": 1,
    "member_group_id": "value",
    "member_group_name": "value",
    "member_host": "value",
    "member_port": 1,
    "members_return": true,
    "name": "value",
    "offset": 1,
    "precise_search": "value"
  }
}
```

```bash
hcloud ROMA ListProjectVpcChannelsV2 --cli-profile=profileName --cli-jsonInput=request.json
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
  project_vpc_channels.[N]
    array<string>    本次查询到的实例VPC通道列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "project_vpc_channels": [
    {
      "balance_strategy": 1,
      "create_time": "2020-07-23T07:24:33Z",
      "id": "105c6902457144a4820dff8b1ad63331",
      "instance_id": "f0fa1789-3b76-433b-a787-9892951c620e",
      "instance_name": "test",
      "member_type": "ip",
      "name": "channel 1",
      "port": 8080,
      "status": 1,
      "type": 1
    },
    {
      "balance_strategy": 2,
      "create_time": "2020-07-23T07:11:57Z",
      "id": "56a7d7358e1b42459c9d730d65b14e59",
      "instance_id": "f0fa1789-3b76-433b-a787-9892951c620e",
      "instance_name": "test",
      "member_type": "ip",
      "name": "channel 2",
      "port": 8088,
      "status": 1,
      "type": 2
    }
  ],
  "size": 2,
  "total": 2
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2011",
  "error_msg": "The request parameters must be specified,parameterName:name. Please refer to the support documentation"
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
