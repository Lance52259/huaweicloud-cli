# ListApplicationsV6

获取我创建的应用列表
当前只支持查询我创建的应用，其中请求参数is_created_by_self需为true

- 云服务：DevStar（DevStar）
- 接口版本：v1
- 请求方式：`GET /v6/applications`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言类型 中文:zh-cn 英文:en-us
  --attention
    optional    boolean    query    是否查询我关注的应用
  --is_created_by_self
    optional    boolean    query    是否查询由我创建
  --keyword
    optional    string    query    搜索关键字,支持按名称和描述搜索，默认null
  --limit
    optional    integer    query    每页显示的条目数量,默认10
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询,默认0
  --project_id
    optional    string    query    所属DevCloud项目id，从 [项目列表接口](https://apiexplorer.developer.huaweicloud.com/apiexplorer/doc?product=DevStar&api=ListProjectsV4) 查询。
  --region_id
    optional    string    query    区域id，从控制台获取方法请参见: [获取区域ID](https://console.huaweicloud.com/iam/?region=cn-north-1&locale=zh-cn#/iam/projects)
  --sort_dir
    optional    array<string>    query    排序方式, desc:降序, asc:升序
  --sort_key
    optional    array<string>    query    排序字段, name：应用名称,created_at:创建时间,updated_at:更新时间
  --topic_id
    optional    string    query    主题id,场景或者部署方式分类id
```

## 请求示例

1. 执行 `hcloud DevStar ListApplicationsV6 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DevStar ListApplicationsV6 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "attention": true,
    "is_created_by_self": true,
    "keyword": "value",
    "limit": 1,
    "offset": 1,
    "project_id": "value",
    "region_id": "value",
    "sort_dir": [
      "value1"
    ],
    "sort_key": [
      "value1"
    ],
    "topic_id": "value"
  }
}
```

```bash
hcloud DevStar ListApplicationsV6 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  applications.[N]
    array<string>    应用详细信息
  count
    integer    应用列表总条数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "applications": [
    {
      "created_at": "2021-03-25T02:35:13Z",
      "creator_name": "张三",
      "description": "应用描述",
      "environment_creation_result": [
        "dev_env",
        "pre_env",
        "product_env"
      ],
      "icon": "应用图片",
      "id": "0633650ed8a7e69212eed4c348eb6b8d",
      "name": "应用名称",
      "pipeline_creation_result": [
        {
          "failure_reason": "",
          "pipeline": {
            "id": "0633650ed8a7e69212eed4c348eb6b8d",
            "last_running_status": "success"
          },
          "status": "success"
        }
      ],
      "project_id": "2633650ed8a7e69212eed4c348eb6b8d",
      "project_name": "所属项目名称",
      "region_id": "cn-north-7",
      "region_name": "区域名称",
      "repository_creation_result": {
        "failure_reason": "",
        "repository": {
          "https_url": "https://codehub.alpha.devcloud.inhuawei.com/nizhiwei00001/AAAAAAA12231ewrefdsadsdfdssfs.git",
          "id": "0633650ed8a7e69212eed4c348eb6b8d",
          "ssh_url": "git@codehub.alpha.devcloud.inhuawei.com:nizhiwei00001/AAAAAAA12231ewrefdsadsdfdssfs.git"
        },
        "status": "success"
      },
      "template_types": [
        "mobile"
      ],
      "updated_at": "2021-03-25T02:35:13Z"
    }
  ],
  "count": 50
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DEVSTAR.1001",
  "error_msg": "project_id : 非法参数"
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
