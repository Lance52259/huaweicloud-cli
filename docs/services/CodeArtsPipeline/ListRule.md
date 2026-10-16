# ListRule

分页获取规则列表

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`GET /v2/{{domain_id}}/rules/query`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    租户ID
  --limit
    required    integer    query    每页显示的条目数量
  --offset
    required    integer    query    偏移量，表示从此偏移量开始查询，offset大于等于0
  --cloud_project_id
    optional    string    query    项目ID
  --name
    optional    string    query    规则名称，用于模糊搜索
  --type
    optional    string    query    类型
```

## 请求示例

1. 执行 `hcloud CodeArtsPipeline ListRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsPipeline ListRule --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "cloud_project_id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "type": "value"
  }
}
```

```bash
hcloud CodeArtsPipeline ListRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "id": "425eba0deaf04596a74cf7967d7fc04d",
      "name": "新建规则-20230919104204",
      "operate_time": 1695091381000,
      "operator": "SectestB",
      "type": "Test",
      "version": "07ef68721822485dba6c326829567095"
    },
    {
      "id": "35a14c7a215745999cd579cfd862982e",
      "name": "0919-0919",
      "operate_time": 1695091297000,
      "operator": "SectestB",
      "type": "Gate",
      "version": "318e271a3fb24a888d5f484244ee994d"
    },
    {
      "id": "fddb790b7b024c6aa8d53e50577b1464",
      "name": "新建规则0919",
      "operate_time": 1695091251000,
      "operator": "SectestB",
      "type": "Gate",
      "version": "185537e4a10e418ba5f8ad424fabbb7e"
    },
    {
      "id": "062f3ca8f9b14eb79af09069a227fc8c",
      "name": "创建规则iam",
      "operate_time": 1695072045000,
      "operator": "testqxy",
      "type": "Gate",
      "version": "c12fb9341230457890993533e03ab374"
    },
    {
      "id": "b3def7ae86d844718de5eb248c1271d3",
      "name": "创建规则iam0023",
      "operate_time": 1694682961000,
      "operator": "SectestB",
      "type": "Gate",
      "version": "58a0ee7673924a1dadcf6ec28d23864c"
    },
    {
      "id": "ce74e818321d4d40b5235c0309fd8cda",
      "name": "apitest-create-1694588962601-QsaY",
      "operate_time": 1694588963000,
      "operator": "devcloud_xxx",
      "type": "Gate",
      "version": "d65df316e067454db9467736412db418"
    },
    {
      "id": "22973b3a02fe439ea8b642b3a6e23e02",
      "name": "代码检查",
      "operate_time": 1694500871000,
      "operator": "testjyw",
      "type": "Gate",
      "version": "14cb09a530c744418013cf254e7dd262"
    },
    {
      "id": "a440107f12ea40439abf7203c0b3c264",
      "name": "新建规则-20230912144025",
      "operate_time": 1694500845000,
      "operator": "testjyw",
      "type": "Build",
      "version": "1e99dbd87183453e9c719ded49cd3f9d"
    },
    {
      "id": "590700d339d44fb9beee87366332509b",
      "name": "新建规则-20230912140536",
      "operate_time": 1694498754000,
      "operator": "devcloud_xxx",
      "type": "Gate",
      "version": "a35c74fc13ea4cdfa32ca541b3b92b2d"
    },
    {
      "id": "defe9a17d6ae468cb7224b080fe418a3",
      "name": "新建规则-20230911100734-chq",
      "operate_time": 1694398087000,
      "operator": "devcloud_xxx",
      "type": "Gate",
      "version": "dbd00db8d87747fda87eb0b9a0a4d3ac"
    }
  ],
  "total": 379
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
