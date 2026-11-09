# CreateRefreshTasks

创建刷新缓存任务。

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`POST /v1.0/cdn/content/refresh-tasks`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --enterprise_project_id
    optional    string    query    当用户开启企业项目功能时，该参数生效，表示在当前企业项目下添加缓存刷新任务，"all"代表所有项目。注意：当使用子帐号调用接口时，该参数必传。
    
    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目id。
  --refresh_task
    required    string    body    缓存刷新设置。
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

1. **获取操作参数JSON骨架**

执行 `hcloud CDN CreateRefreshTasks/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDN CreateRefreshTasks/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "refresh_task": {
      "mode": "all",
      "type": "file",
      "urls": [
        {}
      ],
      "zh_url_encode": false
    }
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CDN CreateRefreshTasks/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  refresh_task
    string    任务ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "refresh_task": "7620242"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
