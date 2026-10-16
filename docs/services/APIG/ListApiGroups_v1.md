# ListApiGroups

查询API分组列表。

如果是租户操作，则查询该租户下所有的分组；如果是管理员操作，则查询的是所有租户的分组。

- 云服务：APIG（APIG）
- 接口版本：v1
- 请求方式：`GET /v1.0/apigw/api-groups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --id
    optional    string    query    API分组编号
  --limit
    optional    integer    query    每页显示的条数，默认值：20
  --name
    optional    string    query    API分组名称
  --offset
    optional    integer    query    页码，默认值：1
  --precise_search
    optional    string    query    指定需要精确匹配查找的参数名称，目前仅支持API分组名称
```

## 请求示例

1. 执行 `hcloud APIG ListApiGroups/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG ListApiGroups/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "precise_search": "value"
  }
}
```

```bash
hcloud APIG ListApiGroups/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    满足条件的分组总数
  size
    integer    本次返回的列表长度
  groups.[N].url_domains.[N].id
    string    域名编号
  groups.[N].url_domains.[N].domain
    string    访问域名
  groups.[N].url_domains.[N].cname_status
    integer    域名cname状态：
    - 1：未解析
    - 2：解析中
    - 3：解析成功
    - 4：解析失败
  groups.[N].url_domains.[N].ssl_id
    string    SSL证书编号
  groups.[N].url_domains.[N].ssl_name
    string    SSL证书名称
  groups.[N].call_limits
    integer    流控时长内分组下的API的总访问次数限制，默认不限，请根据服务的负载能力自行设置
  groups.[N].update_time
    string    最近修改时间
  groups.[N].name
    string    名称
  groups.[N].time_unit
    string    流控的时间单位
  groups.[N].on_sell_status
    integer    是否已上架云商店：
    - 1：已上架
    - 2：未上架
    - 3：审核中
  groups.[N].remark
    string    描述
  groups.[N].sl_domain
    string    系统默认分配的子域名
  groups.[N].sl_domains.[N]
    array<string>    系统默认分配的子域名列表
  groups.[N].id
    string    编号
  groups.[N].time_interval
    integer    流控时长
  groups.[N].register_time
    string    创建时间
  groups.[N].status
    integer    状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "groups": [
    {
      "id": "02a8ab3c-b278-4de5-a096-852829671ae7",
      "name": "api_group_002",
      "on_sell_status": 2,
      "register_time": "2017-12-28T11:57:35Z",
      "remark": "分组002",
      "sl_domain": "19e62eca-43d9-4ce2-a478-b3f48e67fb91.apigw.example.com",
      "sl_domains": [
        "0e91b83b-0774-4e8e-b187-2d695ed4743b.apigw.example.com",
        "0e91b83b-0774-4e8e-b187-2d695ed4743b.apigw.example.cn"
      ],
      "status": 1,
      "update_time": "2017-12-28T11:57:35Z"
    },
    {
      "id": "73c58022-f20d-495a-a188-85d718647f09",
      "name": "api_group_001",
      "on_sell_status": 2,
      "register_time": "2017-12-28T11:57:27Z",
      "remark": "分组001",
      "sl_domain": "c4c230d1-a8f2-4816-b9df-09ac5989180c.apigw.example.com",
      "sl_domains": [
        "qwerb83b-0774-4e8e-b187-2d695ed4743b.apigw.example.com",
        "edsab83b-0774-4e8e-b187-2d695ed4743b.apigw.example.cn"
      ],
      "status": 1,
      "update_time": "2017-12-28T11:57:27Z"
    }
  ],
  "size": 2,
  "total": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
