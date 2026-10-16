# ListApps

查询APP列表。

- 云服务：APIG（APIG）
- 接口版本：v1
- 请求方式：`GET /v1.0/apigw/apps`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --app_key
    optional    string    query    APP的KEY
  --creator
    optional    string    query    APP的创建者。
    - USER：用户自行创建
    - MARKET：云商店分配
  --id
    optional    string    query    编号
  --limit
    optional    integer    query    每页显示的条数，默认值：20
  --name
    optional    string    query    名称
  --offset
    optional    integer    query    页码，默认值：1
  --precise_search
    optional    string    query    指定需要精确匹配查找的参数名称，目前仅支持name
  --status
    optional    integer    query    状态
```

## 请求示例

1. 执行 `hcloud APIG ListApps/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG ListApps/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "app_key": "value",
    "creator": "value",
    "id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "precise_search": "value",
    "status": 1
  }
}
```

```bash
hcloud APIG ListApps/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    符合条件的APP总数
  size
    integer    本次查询返回的列表长度
  apps.[N].creator
    string    APP的创建者
    - USER：用户自行创建
    - MARKET：云商店分配
  apps.[N].update_time
    string    更新时间
  apps.[N].app_key
    string    APP的key
  apps.[N].name
    string    名称
  apps.[N].remark
    string    描述
  apps.[N].id
    string    编号
  apps.[N].app_secret
    string    密钥
  apps.[N].register_time
    string    注册时间
  apps.[N].status
    integer    状态
  apps.[N].bind_num
    integer    绑定的API数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apps": [
    {
      "app_key": "f627fbaa-2c8b-4f58-a690-f478f54d3fe2",
      "app_secret": "******",
      "bind_num": 2,
      "creator": "MARKET",
      "id": "98efd77d-10b5-4eca-8170-ed30a4a286a4",
      "name": "app_002",
      "register_time": "2017-12-28T12:32:50Z",
      "remark": "第二个APP",
      "status": 1,
      "update_time": "2017-12-28T12:32:50Z"
    },
    {
      "app_key": "d49b1cbf-cc81-4a5f-b2a0-61b568e376eb",
      "app_secret": "******",
      "bind_num": 2,
      "creator": "USER",
      "id": "14b399ac-967f-4115-bb62-c0346b4537e9",
      "name": "app_001",
      "register_time": "2017-12-28T12:26:54Z",
      "remark": "第一个APP",
      "status": 1,
      "update_time": "2017-12-28T12:29:35.571Z"
    }
  ],
  "size": 2,
  "total": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
