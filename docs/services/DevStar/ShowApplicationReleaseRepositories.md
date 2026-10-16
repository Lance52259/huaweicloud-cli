# ShowApplicationReleaseRepositories

通过应用Id获取软件发布仓库列表 

- 云服务：DevStar（DevStar）
- 接口版本：v1
- 请求方式：`GET /v1/applications/{{application_id}}/release-repositories`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言类型 中文:zh-cn 英文:en-us
  --application_id
    required    string    path    应用id
  --keyword
    optional    string    query    搜索关键字,支持按名称搜索,默认null
  --limit
    optional    integer    query    每页显示的条目数量,默认10
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询,默认0
  --parent_id
    optional    string    query    父id,仅在仓库类型为ReleaseMan需要
```

## 请求示例

1. 执行 `hcloud DevStar ShowApplicationReleaseRepositories --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DevStar ShowApplicationReleaseRepositories --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "application_id": "value"
  },
  "query": {
    "keyword": "value",
    "limit": 1,
    "offset": 1,
    "parent_id": "value"
  }
}
```

```bash
hcloud DevStar ShowApplicationReleaseRepositories --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  release_repositories.[N].id
    string    软件包id
  release_repositories.[N].name
    string    软件包名称
  release_repositories.[N].download_path
    string    软件包下载地址
  release_repositories.[N].size
    string    软件包大小
  release_repositories.[N].category_name
    string    软件包类型名称
  release_repositories.[N].file_type
    string    文件类型
  release_repositories.[N].created
    string    创建时间
  release_repositories.[N].updated
    string    修改时间
  count
    integer    软件包总条数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 120,
  "release_repositories": [
    {
      "created": "2018-07-06T06:18:55Z",
      "download_path": "swr.cn-north-1.myhuaweicloud.com/namespace/busybox:latest",
      "id": "035265ab4c884312924c08f7a2f88631",
      "name": "aqwxTQ",
      "size": 1304902,
      "updated": "2018-07-06T06:18:55.000+00:00"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DEVSTAR.1001",
  "error_msg": "application_id : 非法参数"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000001",
  "error_msg": "未识别到用户认证信息"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "DEVSTAR.1034",
  "error_msg": "无操作权限"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
