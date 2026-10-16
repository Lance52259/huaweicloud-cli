# ListCloudPhoneServerModelOfferings

查询客户有权限的可用区，及可用区内支持的服务器规格售卖状态列表。

- 云服务：CPH（CPH）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/server-model-offerings`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    最小值1，最大值1000，默认为100。返回的结果中记录数不超过limit值。
  --marker
    optional    string    query    分页标记。从marker指定的下一条数据开始查询。
```

## 请求示例

```bash
hcloud CPH ListCloudPhoneServerModelOfferings --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求的唯一标识ID。
  count
    integer    规格总数。
  models.[N].available_zone
    string    可用区
  models.[N].model_name
    string    云手机服务器规格名
  models.[N].sell_status
    string    云手机服务器规格的售卖状态。 
    - sellout：售罄 
    - available：可用
  page_info.next_marker
    string    返回下一页查询地址。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "models": [
    {
      "available_zone": "cn-east-3a",
      "model_name": "physical.rx1.xlarge.cg",
      "sell_status": "available"
    }
  ],
  "page_info": {
    "next_marker": "cGh5c2ljYWwua2cxLjR4bGFyZ2UuY3AuZGVkaWNhdGVkI2NuLXNvdXRod2VzdC0yNDJi"
  },
  "request_id": "5aac6ab146ba76e5b12a3d00a03a9869"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
