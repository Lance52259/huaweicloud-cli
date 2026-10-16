# ListTwoTemplates

获取公开示例模板列表

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v3
- 请求方式：`GET /v2/repositories/repository-templates`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --page_no
    required    integer    query    分页页数
  --page_size
    required    integer    query    每页数据数
  --date_order
    optional    string    query    模板日期排序
  --enter_type
    optional    string    query    模板分类
  --language
    optional    string    query    语言类型
  --pipeline
    optional    string    query    是否支持流水线
  --platform
    optional    string    query    模板平台类型
  --region
    optional    string    query    大区名称
  --search
    optional    string    query    模板名称
  --type
    optional    string    query    模板公开类型
  --used_time_order
    optional    string    query    模板引用次数排序
```

## 请求示例

1. 执行 `hcloud CodeArtsRepo ListTwoTemplates/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListTwoTemplates/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "date_order": "value",
    "enter_type": "value",
    "language": "value",
    "page_no": 1,
    "page_size": 1,
    "pipeline": "value",
    "platform": "value",
    "region": "value",
    "search": "value",
    "type": "value",
    "used_time_order": "value"
  }
}
```

```bash
hcloud CodeArtsRepo ListTwoTemplates/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error.code
    string    错误码
  error.message
    string    错误信息
  result.projects.[N].id
    integer    模板唯一标识
  result.projects.[N].name
    string    模板名称
  result.projects.[N].template_name
    string    模板关联仓库名称
  result.projects.[N].tags.[N]
    array<string>    模板标签
  result.projects.[N].description
    string    模板描述
  result.projects.[N].brief_introduction
    string    模板简介
  result.projects.[N].auto_pending_pipelines
    integer    是否自动创建流水线
  result.projects.[N].language
    string    模板语言分类
  result.projects.[N].created_at
    string    模板创建时间
  result.projects.[N].used_times
    integer    模板引用次数
  result.projects.[N].liked_times
    integer    模板被点赞次数
  result.projects.[N].creator_name
    string    模板创建人
  result.projects.[N].https_url
    string    模板https链接
  result.total
    integer    模板总数
  status
    string    响应状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "projects": [
      {
        "auto_pending_pipelines": 0,
        "brief_introduction": "javaMavenDemo",
        "created_at": "Sep 25, 2019 4:03:31 PM",
        "creator_name": "repo",
        "description": "javaMavenDemo",
        "https_url": "https://repo.alpha.devcloud.inhuawei.com/chentest00001/javaMavenDemo.git",
        "id": 453613,
        "language": "OTHERS",
        "liked_times": 1,
        "name": "javaMavenDemo",
        "tags": [
          "UnsupportedPipeline",
          "OTHERS",
          "鲲鹏 ARM64"
        ],
        "template_name": "javaMavenDemo",
        "used_times": 58
      }
    ],
    "total": 100
  },
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
