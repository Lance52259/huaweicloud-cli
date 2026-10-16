# CreateRefreshTasks

创建刷新缓存任务。

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`POST /v1.0/cdn/content/refresh-tasks`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --enterprise_project_id
    optional    string    query    当用户开启企业项目功能时，该参数生效，表示在当前企业项目下添加缓存刷新任务，"all"代表所有项目。注意：当使用子帐号调用接口时，该参数必传。
    
    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目id。
  --refresh_task.urls.[N]
    required    array<string>    body    需要刷新的URL必须带有“http://”或“https://”，多个URL用逗号分隔（"url1", "url2"），单个url的长度限制为4096字符，单次最多输入1000个url，如果输入的是目录，支持100个目录刷新。
      > - 如果您需要刷新的URL中有中文，请同时刷新中文URL（输入中文URL且不开启zh_url_encode）和转码后的URL（输入中文URL且开启zh_url_encode）。
      > - 如果您的URL中带有空格，请自行转码后输入，且不要开启URL Encode。
  --refresh_task.mode
    optional    string    body    目录刷新方式，all：刷新目录下全部资源；detect_modify_refresh：刷新目录下已变更的资源，默认值为all。
  --refresh_task.type
    optional    string    body    刷新的类型，其值可以为file：文件，或directory：目录，默认为file。
  --refresh_task.zh_url_encode
    optional    boolean    body    是否对url中的中文字符进行编码后刷新，false代表不开启，true代表开启，开启后仅刷新转码后的URL。
```

## 请求示例

1. 执行 `hcloud CDN CreateRefreshTasks/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDN CreateRefreshTasks/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "refresh_task": {
      "mode": "value",
      "type": "value",
      "urls": [
        {}
      ],
      "zh_url_encode": true
    }
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud CDN CreateRefreshTasks/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "refresh_task": "7620242"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
